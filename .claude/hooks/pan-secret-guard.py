#!/usr/bin/env python3
"""
PreToolUse guard for CLAUDE.md rule 1: no cardholder data, anywhere.

The project holds no card data and has no payment vendor (docs/BRD.md section 10). Rule 1 is
the one rule where a mistake is a compliance incident rather than a bug, so it is worth a
mechanical block rather than a review catch. Three checks:

  1. a card number (Luhn-valid digits) in any file;
  2. a Stripe secret key in any file (Stripe left the stack, so there is no reason for one);
  3. a card field name in SQL, code, config or a page template (CHECKED_TYPES). One name list
     serves every file type.

An Edit is checked as the lines it changes will read afterwards, not only as the new fragment.

This hook is a helper that catches mistakes early. It is not a gate. The PCI guard job in CI is
the gate, and only for what its scans cover. .claude/README.md lists what they cover and what
this hook cannot catch.

Keep this file working on Python 3.9: that is /usr/bin/python3 on the Mac, and a hook that
fails to start does not block anything. Keep every check linear in the size of the input.

Tests: python3 .claude/hooks/test_pan_secret_guard.py

Why Luhn rather than "16 digits": bare digit-matching fires constantly on timestamps, UUID
fragments, and phone numbers. Luhn cuts the false-positive rate to near zero while still
catching every real card number, because real PANs are Luhn-valid by construction.

Exit codes: 0 = allow, 2 = deny (stderr is shown to Claude).
"""
from __future__ import annotations

import json
import os
import re
import sys

# Files that legitimately discuss card fields: the PCI skill's own grep patterns, the
# reviewer checklists, and the data-model docs describing what NOT to store. Matched against
# the path from the repo root, after any .claude/worktrees/<name>/ prefix is taken off.
EXEMPT_PREFIXES = (".claude/", "docs/", "design/")

PAN_CANDIDATE = re.compile(r"(?<!\d)(?:\d[ -]?){12,18}\d(?!\d)")

# UUIDs are everywhere in this codebase and their hyphenated all-digit segments look like
# a separator-formatted card number to a naive scan — and an all-zero run passes Luhn
# (digit sum 0). Strip UUID-shaped text before scanning, and require some digit variety.
UUID_RE = re.compile(
    r"\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b", re.I
)

# Unsplash photo ids ("photo-1500648767791-00dcc994a43e") carry a 13-digit timestamp
# followed by a hyphen and a hex hash that may start with digits — a separator-formatted
# 15-digit run that is Luhn-valid one time in ten. The public pages' placeholder photography
# (web/lib/images.ts) is built from them, so they get the same treatment as UUIDs.
UNSPLASH_RE = re.compile(r"\bphoto-\d{10,13}-[0-9a-f]{12}\b", re.I)


def strip_uuids(text: str) -> str:
    """Blank out UUIDs and Unsplash ids so their digit segments cannot form a false candidate."""
    text = UUID_RE.sub(lambda m: "#" * len(m.group()), text)
    return UNSPLASH_RE.sub(lambda m: "#" * len(m.group()), text)


def plausible_grouping(candidate: str) -> bool:
    """
    A formatted card number is written in groups of at least four digits (4-4-4-4,
    Amex 4-6-5) or as one solid run. SVG path data ("M3 18s2 2 5 2 5-2 5-2 2 2 5 2")
    and similar numeric sequences match the candidate regex as long strings of one- and
    two-digit groups, and one in ten of those is Luhn-valid by chance. Rejecting any
    separator-delimited group shorter than four digits removes that class without
    touching any real PAN format.
    """
    return all(len(group) >= 4 for group in re.split(r"[ -]", candidate))


def plausible_pan(digits: str) -> bool:
    """
    Reject only a single repeated digit (0000000000000000, a placeholder).

    Deliberately NOT stricter. An earlier version required four distinct digits and
    silently stopped catching 4242424242424242 and 4111111111111111 — the two most
    common test PANs in existence, both of which use only two. Stripping UUIDs is what
    removes the false positives; this check exists only for all-zero placeholders.
    """
    return len(set(digits)) >= 2

STRIPE_SECRET = re.compile(r"\bsk_(?:live|test)_[A-Za-z0-9]{8,}")
CARD_FIELD = re.compile(
    r"\b(card_number|cardnumber|raw_pan|\bpan\b|card_cvv|\bcvv\b|\bcvc\b)\b",
    re.IGNORECASE,
)

# --- Card field names ---
#
# The text is split into names (identifiers) and whole quoted strings or labels. Each one is
# compared to the list below after case and separators are folded away, so card_number,
# cardNumber, "card-number" and "Card number" are all the same name. It does not matter where
# in the code the name sits. SQL is read whole, comments included, as it always was.
#
# These pass, on purpose:
#   - prose about cards: "Please leave card numbers out" is a sentence, not a name
#   - lines that are only a comment (// or #), outside SQL
#   - UI and other names that hold no card data: TripCard, cardColors, CardNumberRefusal
#   - camelCase names that start with a CHECK_WORDS word and end in card number: the masking
#     and refusal helpers and their tests, such as HasCardNumber and MaskCardNumbers
#   - the exact (file, name) pairs in ALLOWED_NAMES
CHECKED_TYPES = (
    ".sql", ".psql", ".go", ".kt", ".kts", ".java", ".swift",
    ".yaml", ".yml", ".json", ".jsonc", ".json5", ".jsonl", ".ndjson", ".toml", ".xml",
    ".plist", ".properties", ".proto", ".graphql",
    ".html", ".htm", ".tmpl", ".gohtml", ".templ",
    ".js", ".mjs", ".cjs", ".jsx", ".ts", ".mts", ".tsx",
)
KEY_VALUE_TYPES = (".yaml", ".yml", ".toml", ".properties")
MARKUP_TYPES = (".html", ".htm", ".tmpl", ".gohtml", ".templ", ".xml", ".plist")
SLASH_COMMENT = re.compile(r"^[ \t]*//.*$", re.MULTILINE)
HASH_COMMENT = re.compile(r"^[ \t]*#.*$", re.MULTILINE)

CARD_NUMBER_NAMES = {"cardnumber", "cardnumbers"}
CARD_NAMES = CARD_NUMBER_NAMES | {
    "cardnum", "cardnums", "cardno", "cardnos", "cardnbr", "cardpan",
    "ccnumber", "ccnumbers", "ccnum", "ccno", "ccnbr", "ccpan",
    "creditcard", "creditcardnumber", "debitcardnumber", "primaryaccountnumber",
    "cvv", "cvv2", "cvc", "cvc2", "cardcvv", "cardcvc", "cccsc", "cardcsc",
    "securitycode", "cardverificationvalue", "cardverificationcode",
    "rawpan", "fullpan", "encryptedpan",
}
# Endings that do not change what the field holds: cardNumberInput, cvv_hash, cvvCode.
NAME_TAILS = (
    "encrypted", "enc", "hash", "hashed", "code", "input", "text", "value", "field", "state",
    "raw", "str", "string",
)
CARD_NAMES |= {name + tail for name in CARD_NAMES for tail in NAME_TAILS}
# "pan" alone is also a camera or a gesture word, so it counts only by itself or in these.
CARD_NAMES |= {"pannumber", "panencrypted", "panenc", "panhash", "panhashed"}
CHECK_WORDS = {"has", "is", "looks", "contains", "mask", "find", "test"}

NAME = re.compile(r"\w+(?:-\w+)*")
WORD = re.compile(r"[A-Z]+(?=[A-Z][a-z])|[A-Z]?[a-z]+|[A-Z]+|\d+")
RUN_TOGETHER = re.compile(r"(?<!dis)(?<!post)(?<!score)cardnumbers?$")
NOT_ALNUM = re.compile(r"[^a-z0-9]+")
ESCAPED_CHAR = re.compile(r"\\u([0-9a-fA-F]{4})")
MAX_NAME = 80

# Exact file, exact spelling. Add here only with a reason.
ALLOWED_NAMES = {
    # Tests of the masking and refusal code. They build a sample number at run time and call
    # that local variable "pan".
    "mobile/shared/src/commonTest/kotlin/com/storytail/adventures/domain/agent/"
    "AgentNotificationsTest.kt": {"pan"},
    "web/internal/domain/carddigits/carddigits_test.go": {"pan"},
    "web/internal/domain/paylink/paylink_test.go": {"pan"},
    "web/internal/handlers/agent/trips/paylink_test.go": {"pan"},
    "web/internal/handlers/agent/trips/payments_test.go": {"pan"},
    # Page tests that list the words a page must never show.
    "web/internal/handlers/client/pages_test.go": {"card number", "cardNumber", "cvv"},
    "web/internal/handlers/client/trip_test.go": {"card number", "cvv"},
    # The CI step named "PAN scanner does what it claims".
    ".github/workflows/ci.yml": {"PAN"},
}


def fold(text: str) -> str:
    return NOT_ALNUM.sub("", text.lower())


def is_card_name(name: str) -> bool:
    """True if an identifier (snake, camel, kebab or run together) names card data."""
    if name.lower() == "pan":
        return True
    words = WORD.findall(name[-MAX_NAME:])
    lowered = [w.lower() for w in words]
    # Compare the name's ending, so billing_cvv and guestCardNumber count too. No listed name
    # has more than five words.
    for count in range(1, min(len(lowered), 5) + 1):
        ending = "".join(lowered[-count:])
        if ending in CARD_NAMES:
            is_check = (
                ending in CARD_NUMBER_NAMES
                and lowered[0] in CHECK_WORDS
                and "_" not in name
                and "-" not in name
            )
            return not is_check
    return len(lowered) == 1 and bool(RUN_TOGETHER.search(lowered[0]))


def card_name_in(rel: str, content: str) -> str | None:
    """The first card field name in the text, or None. Files off CHECKED_TYPES are not read."""
    low = rel.lower().rstrip()
    is_sql = "/supabase/migrations/" in "/" + low or low.endswith((".sql", ".psql"))
    is_key_value = low.endswith(KEY_VALUE_TYPES)
    if not is_sql and not low.endswith(CHECKED_TYPES):
        return None
    if is_sql:
        match = CARD_FIELD.search(content)
        if match:
            return match.group()

    allowed = ALLOWED_NAMES.get(rel, frozenset())
    if is_key_value:
        content = HASH_COMMENT.sub("", content)
    elif not is_sql and not low.endswith(MARKUP_TYPES):
        content = SLASH_COMMENT.sub("", content)
    text = ESCAPED_CHAR.sub(lambda m: chr(int(m.group(1), 16)), content)
    text = re.sub(r"\\[nrt]", " ", text)

    for name in set(NAME.findall(text)):
        pieces = name.split("-") if "-" in name else [name]
        # Outside quotes, only markup and config have names with a hyphen in them.
        if len(pieces) > 1 and (is_key_value or low.endswith(MARKUP_TYPES)):
            pieces.append(name)
        for piece in pieces:
            # A piece of a hyphenated name: "pan-y" is a CSS gesture, not a card.
            if piece != name and piece.lower() == "pan":
                continue
            if is_card_name(piece) and piece not in allowed:
                return piece

    # Whole quoted strings and page labels. Splitting on every quote and angle bracket looks at
    # each stretch between two of them, so an apostrophe cannot put the pairing out of step.
    chunks = re.split(r"[\"'`<>]", text)
    if is_key_value:
        chunks += re.split(r"[\n:={},]", text)
    for chunk in set(chunks):
        chunk = chunk.strip()
        if not chunk or len(chunk) > MAX_NAME or chunk in allowed:
            continue
        if fold(chunk) in CARD_NAMES or (NAME.fullmatch(chunk) and is_card_name(chunk)):
            return chunk
    return None


def changed_lines(target: str, tool_input: dict) -> str:
    """
    The full lines an Edit changes, as they will read afterwards. Empty if that cannot be
    worked out (not an Edit, file unreadable, old text not found or not text); the caller
    always checks the new fragment as well.
    """
    old, new = tool_input.get("old_string"), tool_input.get("new_string") or ""
    if not old or not isinstance(old, str):
        return ""
    try:
        if os.path.getsize(target) > 20_000_000:
            return ""
        with open(target, encoding="utf-8", errors="replace") as handle:
            before = handle.read()
    except (OSError, ValueError):
        return ""
    parts = before.split(old, -1 if tool_input.get("replace_all") else 1)
    after = new.join(parts)
    lines, position, done = [], 0, 0
    for part in parts[:-1]:
        position += len(part)
        stop = position + len(new)
        if stop > done or not done:
            begin = max(after.rfind("\n", done, position) + 1, done)
            finish = after.find("\n", stop)
            done = len(after) if finish < 0 else finish
            lines.append(after[begin:done])
        position = stop
    return "\n".join(lines)


def _git_root(start: str) -> str | None:
    """Walk up for a .git entry (a folder in the main checkout, a file in a worktree)."""
    current = os.path.abspath(start)
    while True:
        if os.path.exists(os.path.join(current, ".git")):
            return current
        parent = os.path.dirname(current)
        if parent == current:
            return None
        current = parent


def relative(target: str, start: str) -> str:
    try:
        return os.path.relpath(target, start).replace(os.sep, "/")
    except ValueError:
        return target.replace(os.sep, "/")


def repo_path(target: str, cwd: str) -> str:
    """
    The target as a path from the repo root, so a file is judged the same way whatever folder
    the session started in and whichever worktree the file is in.

    A file outside the repo comes back starting with "..". It is still checked.
    """
    start = os.path.abspath(os.environ.get("CLAUDE_PROJECT_DIR") or cwd)
    root = _git_root(start) or start
    # In a worktree session the root is <main>/.claude/worktrees/<name>. Use <main>, so a
    # file in another worktree is placed correctly too. macOS ignores letter case in file
    # names, so the worktree folder is matched without case.
    root = re.sub(r"(?i)/\.claude/worktrees/[^/]+$", "", root.replace(os.sep, "/")) or "/"
    rel = relative(target, root)
    # A worktree is a full checkout one level down (see stack-boundary-guard.py).
    while rel.lower().startswith(".claude/worktrees/") and rel.count("/") >= 3:
        rel = rel.split("/", 3)[3]
    return rel


def is_exempt(rel: str, target: str, cwd: str) -> bool:
    """
    Skip the checks only when the path is exempt from the repo root AND from the session
    folder. The second half keeps a session started inside docs/ or design/ fully checked.
    """
    from_session = relative(target, os.path.abspath(cwd))
    return rel.startswith(EXEMPT_PREFIXES) and from_session.startswith(("..",) + EXEMPT_PREFIXES)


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


def main() -> int:
    try:
        payload = json.load(sys.stdin)
        tool_input = payload.get("tool_input") or {}
        path = tool_input.get("file_path") or ""
        cwd = payload.get("cwd") or os.getcwd()
        content = (tool_input.get("content") or "") + (tool_input.get("new_string") or "")
        if not (isinstance(path, str) and isinstance(cwd, str) and isinstance(content, str)):
            raise TypeError("unexpected field type")
    except Exception as err:
        # Allowed on purpose. If a Claude Code update changes the payload shape, blocking here
        # would refuse every edit, including the one that fixes this file. Say so out loud
        # instead; the CI scan (.github/scripts/scan_pan.py) is the second net.
        print(
            f"pan-secret-guard: WARNING, could not read the payload ({type(err).__name__}), "
            "so this write was NOT checked for card data.",
            file=sys.stderr,
        )
        return 0

    if not path:
        return 0

    target = os.path.abspath(os.path.join(cwd, path))
    rel = repo_path(target, cwd)
    if is_exempt(rel, target, cwd):
        return 0

    content = content + "\n" + changed_lines(target, tool_input)
    if not content.strip():
        return 0

    for match in PAN_CANDIDATE.finditer(strip_uuids(content)):
        digits = re.sub(r"[ -]", "", match.group())
        if (
                13 <= len(digits) <= 19
                and plausible_grouping(match.group())
                and plausible_pan(digits)
                and luhn_ok(digits)
            ):
            print(
                f"Possible cardholder PAN in {rel} (CLAUDE.md rule 1).\n"
                f"A {len(digits)}-digit Luhn-valid number was found. Card numbers are never "
                f"accepted, stored, logged, or committed, and that includes test numbers. The "
                f"project holds no card data and has no payment vendor. See docs/BRD.md "
                f"section 10.",
                file=sys.stderr,
            )
            return 2

    if STRIPE_SECRET.search(content):
        print(
            f"Stripe secret key literal in {rel}.\n"
            "The project has no payment vendor, so it should have no Stripe key at all. Never "
            "put a secret key in the repo, CI config, or an .env file that could be committed.",
            file=sys.stderr,
        )
        return 2

    name = card_name_in(rel, content)
    if name:
        print(
            f"Card-data field name {name!r} in {rel} (CLAUDE.md rule 1).\n"
            "The project holds no card data and has no payment vendor: clients pay suppliers "
            "through a pay link. Bringing card fields back needs a new decision from the "
            "owner. See docs/BRD.md section 10 and docs/Data-Model.md section 18.",
            file=sys.stderr,
        )
        return 2

    return 0


if __name__ == "__main__":
    sys.exit(main())
