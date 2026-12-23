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

Two passes over each file:
  - the plain rule this scan began with: one solid run, or groups of four digits or more with a
    single space or hyphen between them;
  - a wider one that also reads dots, commas, line breaks and joined string pieces, but only in
    the group sizes cards are printed in (CARD_LAYOUTS).
The self-test holds a copy of the first rule and checks that nothing it reports is ever lost.

What it cannot see: files under SKIP_DIRS and binary files; groups more than MAX_GAP characters
apart unless they are joined strings (so an HTML entity or a deep indent between groups hides
one); unusual group sizes with an unusual gap; a card number inside a run of more than 19
digits; and digits put together by code, which is how a test is meant to build one.

Run: python3 .github/scripts/scan_pan.py [--self-test]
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

# The plain rule: one run of 13 to 19 digits, or groups with a single space or hyphen between.
PLAIN = re.compile(r"(?<!\d)(?:\d[ -]?){12,18}\d(?!\d)")

# The wider rule: a run of digits, and how far apart two runs may sit and still be one number.
# Three characters covers a dot, a slash, a double space, `","` in a JSON array, and a line
# break with a two-space indent.
DIGIT_RUN = re.compile(r"\d+")
MAX_GAP = 3
# Two string pieces joined with a plus, however the plus is spaced or wrapped: `"+"`, `" + "`, a
# plus at the end of a line (Go, Kotlin) or at the start of the next (JS, Python). One space or
# hyphen may sit inside the quotes, and a Python prefix letter in front of the second piece.
JOINED = re.compile(r"""[ -]?["'`]{1,3}\s{0,80}\+\s{0,80}[bfruBFRU]{0,2}["'`]{1,3}[ -]?""")
MAX_JOIN = 180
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
# patterns use ('0195a2c0-1a00-7000-8000-00000003' || n). Left in place when what follows the
# first hyphen is itself a card number in hyphenated groups: see blank_uuid_prefix.
UUID_PREFIX_RE = re.compile(
    r"\b[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{1,11}(?![0-9a-f])", re.I
)

# Unicode escapes ("\u2022\u2022", "\U00002022"): their digits name a character, not a digit.
# Four in a row look like four groups of four once a short gap is allowed between groups.
# The case of the u matters: \U takes eight hex digits and \u takes four, so ignoring case here
# would blank four digits of whatever follows a short one.
ESCAPE_RE = re.compile(r"\\(?:U[0-9a-fA-F]{8}|u[0-9a-fA-F]{4})")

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


def blank(m: re.Match) -> str:
    return "#" * len(m.group())


def blank_uuid_prefix(m: re.Match) -> str:
    """Blank the front of a UUID, unless a hyphenated card number starts at its second group."""
    after_first_group = m.start() + 9
    for groups in (3, 4):
        tail = re.compile(r"\d{4}(?:-\d{4}){3}" + (r"-\d{3}" if groups == 4 else "") + r"(?!\d)")
        card = tail.match(m.string, after_first_group)
        if card and is_card(card.group().replace("-", "")):
            return m.group()
    return blank(m)


def strip_ids(text: str) -> str:
    """Blank out whole UUIDs, Unsplash ids and migration stamps. Both passes start from this."""
    text = UNSPLASH_RE.sub(blank, UUID_RE.sub(blank, text))
    return MIGRATION_TS_RE.sub(
        lambda m: blank(m) if is_migration_timestamp(m.group()) else m.group(), text
    )


def strip_for_wide_pass(text: str) -> str:
    """Also blank what only the wider pass would misread: cut-short UUIDs and escapes."""
    return ESCAPE_RE.sub(blank, UUID_PREFIX_RE.sub(blank_uuid_prefix, text))


def plausible_grouping(groups: list[str], gaps: list[str]) -> bool:
    """
    A formatted card number is written in groups of at least four digits or as one solid run.
    SVG path data ("M3 18s2 2 5 2 5-2 5-2 2 2 5 2") and similar sequences are long strings of
    one- and two-digit groups, and one in ten of those is Luhn-valid by chance.

    With a single space or hyphen between groups, any grouping of four or more counts. Any
    other gap also turns up in ordinary data (coordinates, dates, lists of ids), so there the
    groups must be laid out the way cards are printed.
    """
    if tuple(map(len, groups)) in CARD_LAYOUTS:
        return True  # asked first: the 19-digit layout ends in a group of three
    return all(len(group) >= 4 for group in groups) and all(gap in (" ", "-") for gap in gaps)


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


def is_card(digits: str) -> bool:
    return 13 <= len(digits) <= 19 and plausible_pan(digits) and luhn_ok(digits)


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


def with_check_digit(body: str) -> str:
    return next(body + d for d in "0123456789" if luhn_ok(body + d))


def grouped(digits: str, gap: str, *sizes: int) -> str:
    """The digits in groups of the given sizes (fours by default), joined by `gap`."""
    out, at = [], 0
    for size in sizes or (4,) * (len(digits) // 4):
        out.append(digits[at : at + size])
        at += size
    return gap.join(out)


# Nineteen digits, and a sixteen whose second and third groups open the way a version 7 UUID's do.
NINETEEN = with_check_digit("6011" + "0009" * 3 + "42")
UUID_LIKE = with_check_digit("4242" + "7242" + "9242" + "424")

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
    (grouped(VISA, '" + "', 8, 8), "two joined pieces, spaced the way gofmt writes them"),
    (grouped(VISA, '" + "'), "four joined pieces"),
    (grouped(VISA, ' " + "'), "four joined pieces with a space inside the quotes"),
    (grouped(VISA, '" +\n\t\t"', 8, 8), "joined over a line break, plus first (Go, Kotlin)"),
    (grouped(VISA, "'\n        + '", 8, 8), "joined over a line break, plus second (JS, Python)"),
    (grouped(VISA, "' + f'", 8, 8), "joined to a prefixed Python string"),
    (NINETEEN, "nineteen digits"),
    (grouped(NINETEEN, " ", 4, 4, 4, 4, 3), "nineteen digits, spaced as printed"),
    (grouped(NINETEEN, "-", 4, 4, 4, 4, 3), "nineteen digits, hyphenated as printed"),
    (grouped(NINETEEN, ".", 4, 4, 4, 4, 3), "nineteen digits, dotted as printed"),
    ("\\u00a0" + VISA, "right after a short escape"),
    ("\\u00ab" + AMEX, "15 digits right after a short escape"),
    ("\\u2022" + NINETEEN, "19 digits right after a short escape"),
    ("\\u2022" + grouped(VISA, " "), "spaced fours right after a short escape"),
    ("\\u00a0" + grouped(VISA, "-"), "hyphenated fours right after a short escape"),
    ("\\U0001F4B3" + VISA, "right after a long escape"),
    ("deadbeef-" + grouped(UUID_LIKE, "-"), "hyphenated fours after a hex word, shaped like a UUID"),
    ("20261222-" + grouped(UUID_LIKE, "-"), "the same after a date"),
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


def plain_pass(text: str) -> list[tuple[int, int]]:
    found = []
    for m in PLAIN.finditer(text):
        groups = re.split(r"[ -]", m.group())
        if all(len(group) >= 4 for group in groups) and is_card("".join(groups)):
            found.append((m.start(), sum(map(len, groups))))
    return found


def close_enough(gap: str) -> bool:
    return len(gap) <= MAX_GAP or (
        len(gap) <= MAX_JOIN and "+" in gap and JOINED.fullmatch(gap) is not None
    )


def wide_pass(text: str) -> list[tuple[int, int]]:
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
                if not close_enough(gap):
                    break
                gaps.append(gap)
            groups.append(text[runs[k][0] : runs[k][1]])
            digits = "".join(groups)
            if len(digits) > 19:
                break
            if len(digits) >= 13 and plausible_grouping(groups, gaps) and is_card(digits):
                found.append((start, len(digits)))
                last_end = runs[k][1]
                break
    return found


def card_offsets(text: str) -> list[tuple[int, int]]:
    """(offset, digit count) for everything in the text that reads as a card number."""
    text = strip_ids(text)
    return sorted({*plain_pass(text), *wide_pass(strip_for_wide_pass(text))})


# ── Never less than before ────────────────────────────────────────────────────
#
# OLD RULE, KEPT ONLY TO PROVE WE NEVER CATCH LESS. This is the matcher as it stood before the
# wider pass was added (commit b09e8626). Nothing but the self-test calls it. Do not tidy it, do
# not make it share code with the live rule, and do not change it when the live rule changes.
OLD_CANDIDATE = re.compile(r"(?<!\d)(?:\d[ -]?){12,18}\d(?!\d)")
OLD_UUID = re.compile(r"\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b", re.I)
OLD_UNSPLASH = re.compile(r"\bphoto-\d{10,13}-[0-9a-f]{12}\b", re.I)
OLD_STAMP = re.compile(
    r"(?<!\d)20\d\d(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01])(?:[01]\d|2[0-3])[0-5]\d[0-5]\d(?!\d)"
)


def old_rule(text: str) -> bool:
    for line in text.splitlines():
        for known in (OLD_UUID, OLD_UNSPLASH, OLD_STAMP):
            line = known.sub(lambda m: "#" * len(m.group()), line)
        for m in OLD_CANDIDATE.finditer(line):
            groups = re.split(r"[ -]", m.group())
            digits = "".join(groups)
            doubled = [int(d) * (1 + i % 2) for i, d in enumerate(reversed(digits))]
            if (
                all(len(group) >= 4 for group in groups)
                and len(set(digits)) >= 2
                and sum(n - 9 if n > 9 else n for n in doubled) % 10 == 0
            ):
                return True
    return False


def never_less_cases() -> list[str]:
    """Card numbers of every length and layout, behind and between things that get blanked."""
    layouts = {
        13: [(13,), (4, 4, 5)],
        14: [(14,), (4, 6, 4)],
        15: [(15,), (4, 6, 5)],
        16: [(16,), (4, 4, 4, 4), (8, 8), (4, 4, 8), (6, 10)],
        19: [(19,), (4, 4, 4, 4, 3), (6, 13), (4, 4, 4, 7)],
    }
    backslash = chr(92)
    fronts = ["", "x", "2026 ", "20261222-", "deadbeef-", "abcdefab-", "DEADBEEF-", "0195a2c0-1a00-"]
    fronts += [backslash + e for e in ("u00ab", "u00a0", "u2022", "u4242", "u4242 ", "U0001F4B3")]
    backs = ["", "x", "-9abc-1", " 2026", '"']
    cases = [text for text, _ in SELF_TEST_CAUGHT + SELF_TEST_IGNORED]
    for length, sizes in layouts.items():
        for lead in ("3", "4", "42", "5"):
            # A second group opening 7 and a third opening 9 is what a version 7 UUID looks like.
            for middle in ("0", "2718281", "7182981", "0007000800000000"):
                body = (lead * 4)[:4] + middle * 4
                digits = with_check_digit(body[: length - 1])
                cases += [
                    front + grouped(digits, gap, *layout) + back
                    for layout in sizes
                    for gap in (" ", "-", ".", '" + "')
                    for front in fronts
                    for back in backs
                ]
    return cases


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

    cases = never_less_cases()
    before = [text for text in cases if old_rule(text)]
    lost = [text for text in before if not card_offsets(text)]
    if lost:
        # Digits hidden, so a failure does not print a card-shaped value into a public log.
        shape = re.sub(r"\d", "9", lost[0])
        failures.append(f"LOST    {len(lost)} case(s) the old rule reported, such as {shape!r}")
    if len(before) < 500:
        failures.append(f"the old-rule comparison only had {len(before)} cases to compare")

    if failures:
        print("::error::scan_pan self-test failed — the guard does not do what it claims.")
        for f in failures:
            print(f"  {f}")
        return 1
    print(
        f"scan_pan self-test OK — {len(SELF_TEST_CAUGHT)} caught, "
        f"{len(SELF_TEST_IGNORED)} correctly ignored, "
        f"all {len(before)} old-rule catches kept."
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
