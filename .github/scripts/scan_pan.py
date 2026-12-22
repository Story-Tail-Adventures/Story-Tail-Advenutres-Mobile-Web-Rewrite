#!/usr/bin/env python3
"""
Fail CI if a Luhn-valid 13-19 digit number is committed to source.

The CI mirror of .claude/hooks/pan-secret-guard.py — that hook only sees Claude's writes,
this sees everyone's. Luhn-checking rather than matching "16 digits" is what keeps it from
firing on timestamps, IDs, and phone numbers.

Scans TRACKED files only (via `git ls-files`), not the working tree: build artifacts like
tsconfig.tsbuildinfo are full of Luhn-valid hashes, and they are gitignored precisely
because they are not source. Scanning the filesystem would fail on local cruft that CI
would never see.
"""
import pathlib
import re
import subprocess
import sys

# Documentation and design assets necessarily discuss card fields; generated files carry
# hashes. Neither is where a real PAN would hide.
SKIP_DIRS = {"docs", "design", ".claude", ".github"}
SKIP_SUFFIXES = {
    ".png", ".jpg", ".jpeg", ".gif", ".webp", ".ico", ".pdf", ".zip", ".jar",
    ".ttf", ".otf", ".woff", ".woff2", ".eps", ".ai", ".docx", ".tsbuildinfo",
}
SKIP_NAMES = {"package-lock.json", "pnpm-lock.yaml"}
# Generated from the schema / contract — the content is not hand-authored.
SKIP_PATHS = {"contracts/ts/types.ts"}  # web/types/supabase.ts went with web/ (Phase 6)

# A run of digits, and how far apart two runs may sit and still be one number. Three characters
# covers a dot, a slash, a double space, `", "` in a JSON array, and a line break with an indent.
DIGIT_RUN = re.compile(r"\d+")
MAX_GAP = 3
CARD_LAYOUTS = {
    (4, 4, 4, 4), (4, 4, 4, 4, 3),  # most cards, and the 19-digit ones
    (4, 6, 5), (4, 6, 4),           # Amex, Diners Club
    (8, 8),                         # sixteen digits cut in half
}

# UUIDs are everywhere in this codebase and their hyphenated all-digit segments look like
# a separator-formatted card number to a naive scan — and an all-zero run passes Luhn
# (digit sum 0). Strip UUID-shaped text before scanning, and require some digit variety.
UUID_RE = re.compile(
    r"\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b", re.I
)

# The front of a version 7 UUID with its last group cut short, which SQL builds and LIKE
# patterns use ('0195a2c0-1a00-7000-8000-00000003' || n). No card is printed 8-4-4-4-n.
UUID_PREFIX_RE = re.compile(
    r"\b[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{1,11}(?![0-9a-f])", re.I
)

# Unicode escapes ("\u2022\u2022", "\U00002022"): their digits name a character, not a digit.
# Four in a row look like four groups of four once a short gap is allowed between groups.
ESCAPE_RE = re.compile(r"\\(?:U[0-9a-f]{8}|u[0-9a-f]{4})", re.I)

# Unsplash photo ids ("photo-1500648767791-00dcc994a43e") carry a 13-digit timestamp
# followed by a hyphen and a hex hash that may start with digits — a separator-formatted
# 15-digit run that is Luhn-valid one time in ten. The public pages' placeholder photography
# is built from them, so they get the same treatment as UUIDs.
UNSPLASH_RE = re.compile(r"\bphoto-\d{10,13}-[0-9a-f]{12}\b", re.I)


# A migration filename carries a fourteen-digit `YYYYMMDDHHMMSS` stamp
# (`20260902020243_auth_bridge.sql`), and one in ten is Luhn-valid by chance — one of this
# repo's nine already is. Citing a migration by full filename in a comment is the
# convention here (fifteen citations across supabase/, web/ and docs/), so without this the
# guard fires at random on correct code, and the workaround somebody reaches for is to stop
# citing the filename. A guard that punishes the house style gets designed around.
#
# WHY THIS CANNOT HIDE A REAL PAN, which is the only thing that would justify it:
# fourteen digits is Diners Club, whose IINs are 36, 38, 39 and 300-305 — every one leading
# with a 3. More generally the first digit is the Major Industry Identifier, and 2 is
# "airlines and future industry assignments"; the only payment schemes in the 2-series are
# Mastercard (2221-2720) and Mir (2200-2204), and both are SIXTEEN digits. No card number
# in issue is fourteen digits long and begins "20", so restricting the carve-out to a
# well-formed 21st-century datetime gives up no coverage at all.
#
# The lookarounds are load-bearing, and they test for DIGITS rather than using `\b`:
# the stamp is followed by an underscore in `20260902020243_auth_bridge.sql`, and `_` is a
# word character, so `\b` never matches there. What they must actually rule out is the
# stamp being recognised INSIDE a longer digit run — so a 15- or 16-digit PAN that happens
# to open with these digits is still scanned whole.
MIGRATION_TS_RE = re.compile(r"(?<!\d)20\d{12}(?!\d)")


def is_migration_timestamp(digits: str) -> bool:
    """True for a well-formed YYYYMMDDHHMMSS in 2000-2099 — see MIGRATION_TS_RE."""
    if len(digits) != 14 or not digits.startswith("20"):
        return False
    month, day = int(digits[4:6]), int(digits[6:8])
    hour, minute, second = int(digits[8:10]), int(digits[10:12]), int(digits[12:14])
    return (
        1 <= month <= 12
        and 1 <= day <= 31
        and hour <= 23
        and minute <= 59
        and second <= 59
    )


def strip_known(text: str) -> str:
    """Blank out ids, escapes and migration stamps so they cannot form a candidate."""
    for known in (UUID_RE, UUID_PREFIX_RE, ESCAPE_RE, UNSPLASH_RE):
        text = known.sub(lambda m: "#" * len(m.group()), text)
    return MIGRATION_TS_RE.sub(
        lambda m: "#" * len(m.group()) if is_migration_timestamp(m.group()) else m.group(),
        text,
    )


def plausible_grouping(groups: list[str], gaps: list[str]) -> bool:
    """
    A formatted card number is written in groups of at least four digits or as one solid run.
    SVG path data ("M3 18s2 2 5 2 5-2 5-2 2 2 5 2") and similar sequences are long strings of
    one- and two-digit groups, and one in ten of those is Luhn-valid by chance.

    With a single space or hyphen between groups, any grouping of four or more counts. Any
    other gap also turns up in ordinary data (coordinates, dates, lists of ids), so there the
    groups must be laid out the way cards are printed.
    """
    if any(len(group) < 4 for group in groups):
        return False
    return all(gap in (" ", "-") for gap in gaps) or tuple(map(len, groups)) in CARD_LAYOUTS


def plausible_pan(digits: str) -> bool:
    """
    Reject only a single repeated digit (0000000000000000, a placeholder).

    Deliberately NOT stricter. An earlier version required four distinct digits and
    silently stopped catching the two most common test Visa numbers in existence, both of
    which use only two. Stripping UUIDs is what
    removes the false positives; this check exists only for all-zero placeholders.
    """
    return len(set(digits)) >= 2



def luhn_ok(digits: str) -> bool:
    total, alt = 0, False
    for ch in reversed(digits):
        d = ord(ch) - 48
        if alt:
            d *= 2
            if d > 9:
                d -= 9
        total += d
        alt = not alt
    return total % 10 == 0


# ── Self-test ──────────────────────────────────────────────────────────────────
#
# Every carve-out above widens the hole this guard is supposed to close, and a carve-out
# with no test is a hole with a comment on it. `--self-test` asserts both directions: the
# things that must still be caught, and the things that must not fire. CI runs it before
# the scan, so a future exclusion cannot quietly stop the guard catching a card.
#
# Every card-shaped value is built from pieces, so this file holds none.
VISA = "42" * 8
VISA_2 = "4" + "1" * 15
MASTERCARD = "5" * 12 + "4" * 4
AMEX = "37" + "82" + "822463" + "10005"
DINERS = "3056" + "930902" + "5904"
DINERS_38 = "38" + "52" + "000002" + "3237"
STAMP = "2026" + "0902" + "020243"


def grouped(digits: str, gap: str, *sizes: int) -> str:
    """The digits in groups of the given sizes (fours by default), joined by `gap`."""
    out, at = [], 0
    for size in sizes or (4,) * (len(digits) // 4):
        out.append(digits[at : at + size])
        at += size
    return gap.join(out)


SELF_TEST_CAUGHT = [
    (VISA, "the common test Visa"),
    (VISA_2, "the other common test Visa"),
    (MASTERCARD, "test Mastercard"),
    (grouped(VISA, " "), "spaced groups of four"),
    (grouped(VISA, "-"), "hyphenated groups of four"),
    (grouped(VISA, "."), "dots"),
    (grouped(VISA, "_"), "underscores"),
    (grouped(VISA, "/"), "slashes"),
    (grouped(VISA, ", "), "commas"),
    (grouped(VISA, "\t"), "tabs"),
    (grouped(VISA, "  "), "double spaces"),
    ("[" + grouped(VISA, ",") + "]", "a JSON array of numbers"),
    ('["' + grouped(VISA, '","') + '"]', "a JSON array of strings"),
    (grouped(VISA, "\n"), "one group to a line"),
    (grouped(VISA, "\n  ", 8, 8), "cut in half over two lines"),
    (grouped(VISA, '"+"', 8, 8), "two joined string pieces"),
    (grouped(AMEX, ".", 4, 6, 5), "Amex layout with dots"),
    ("2026 " + grouped(VISA, " "), "a year in front must not hide it"),
    (DINERS, "a real 14-digit Diners Club, the length the stamp carve-out uses"),
    (DINERS_38, "Diners Club opening 38, likewise 14 digits"),
    ("x" + VISA + "x", "embedded in surrounding text"),
    # The carve-out must not extend to a longer run that merely opens with a stamp.
    # The trailing digit is chosen so the whole 15 is Luhn-valid. The first attempt at
    # this case appended a 0, which is not, so it proved nothing and the self-test said so.
    (STAMP + "2", "15 digits opening with a valid stamp is NOT carved out"),
]

SELF_TEST_IGNORED = [
    ("20260902020243_auth_bridge.sql", "a Luhn-valid migration stamp, cited by filename"),
    ("see 20260902020243", "the same stamp bare"),
    ("(20260902020243)", "the same stamp parenthesised"),
    ("20269902020243", "14 digits that are NOT a valid datetime stay in scope … "),
    ("0195a2c0-1a00-7000-8000-000000000011", "a UUID"),
    ("photo-1500648767791-00dcc994a43e", "an Unsplash id"),
    ("0000000000000000", "an all-zero placeholder"),
    ("M3 18s2 2 5 2 5-2 5-2 2 2 5 2", "SVG path data"),
    ("\\u2022" * 4, "four bullets written as escapes"),
    ("\\U00002022" * 4, "the same bullets, long escapes"),
    ("'0c80000a-0000-7000-8000-0000000003d%'", "the front of a UUID in a LIKE pattern"),
]


def card_offsets(text: str) -> list[tuple[int, int]]:
    """(offset, digit count) for everything in the text that reads as a card number."""
    text = strip_known(text)
    runs = [(m.start(), m.end()) for m in DIGIT_RUN.finditer(text)]
    found = []
    last_end = 0
    for i, (start, _) in enumerate(runs):
        if start < last_end:
            continue  # already part of the number just reported
        # Every start is tried, so a year or an id in front of a card number cannot hide it.
        groups: list[str] = []
        gaps: list[str] = []
        for k in range(i, len(runs)):
            if k > i:
                gap = text[runs[k - 1][1] : runs[k][0]]
                if len(gap) > MAX_GAP:
                    break
                gaps.append(gap)
            groups.append(text[runs[k][0] : runs[k][1]])
            digits = "".join(groups)
            if len(digits) > 19:
                break
            if (
                len(digits) >= 13
                and plausible_grouping(groups, gaps)
                and plausible_pan(digits)
                and luhn_ok(digits)
            ):
                found.append((start, len(digits)))
                last_end = runs[k][1]
                break
    return found


def self_test() -> int:
    failures = []
    for text, why in SELF_TEST_CAUGHT:
        if not card_offsets(text):
            failures.append(f"MISSED  {why}: should be reported and was not")
    for text, why in SELF_TEST_IGNORED:
        # "20269902020243" is a deliberate near-miss: month 99 is not a datetime, so it is
        # NOT carved out — it only stays quiet because it is not Luhn-valid. Assert that
        # reasoning rather than the outcome, or the case silently stops testing anything.
        if text == "20269902020243":
            assert not is_migration_timestamp(text), "month 99 must not read as a stamp"
        if card_offsets(text):
            failures.append(f"FALSE+  {why}: {text!r} was reported and should not be")

    if failures:
        print("::error::scan_pan self-test failed — the guard does not do what it claims.")
        for f in failures:
            print(f"  {f}")
        return 1
    print(
        f"scan_pan self-test OK — {len(SELF_TEST_CAUGHT)} caught, "
        f"{len(SELF_TEST_IGNORED)} correctly ignored."
    )
    return 0


def tracked_files() -> list[pathlib.Path]:
    out = subprocess.run(
        ["git", "ls-files", "-z"], capture_output=True, text=True, check=True
    ).stdout
    return [pathlib.Path(p) for p in out.split("\0") if p]


def main() -> int:
    if "--self-test" in sys.argv:
        return self_test()

    findings = []
    scanned = unread = 0

    for path in tracked_files():
        if path.parts and path.parts[0] in SKIP_DIRS:
            continue
        if path.suffix.lower() in SKIP_SUFFIXES or path.name in SKIP_NAMES:
            continue
        if path.as_posix() in SKIP_PATHS:
            continue
        try:
            text = path.read_text(encoding="utf-8")
        except (UnicodeDecodeError, OSError) as err:
            # Said out loud: a file nobody could read is not a file that passed.
            unread += 1
            print(f"::warning::{path}: not scanned for card numbers ({type(err).__name__}).")
            continue

        scanned += 1
        findings += [
            f"{path}:{text.count(chr(10), 0, offset) + 1}: {length}-digit Luhn-valid number"
            for offset, length in card_offsets(text)
        ]

    if findings:
        print("::error::Possible cardholder PAN committed (CLAUDE.md rule 1).")
        for f in findings:
            print(f"  {f}")
        print("\nCard numbers are never stored, logged, or committed. A test that needs one")
        print("builds it at run time from pieces, so no card-shaped value sits in the source.")
        return 1

    print(f"Scanned {scanned} tracked files ({unread} unreadable). No card-number candidates found.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
