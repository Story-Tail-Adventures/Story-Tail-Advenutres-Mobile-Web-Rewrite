#!/usr/bin/env python3
"""
PreToolUse guard for CLAUDE.md rule 1: no cardholder data, anywhere.

The project holds no card data and has no payment vendor (docs/BRD.md section 10). Rule 1 is
the one rule where a mistake is a compliance incident rather than a bug, so it is worth a
mechanical block rather than a review catch. Three checks:

  1. a card number (Luhn-valid digits) in any file;
  2. a Stripe secret key in any file (Stripe left the stack, so there is no reason for one);
  3. a card field name: any mention in SQL, and a DECLARATION in Go, Kotlin, YAML or JSON.

Tests: python3 .claude/hooks/test_pan_secret_guard.py

Why Luhn rather than "16 digits": bare digit-matching fires constantly on timestamps, UUID
fragments, and phone numbers. Luhn cuts the false-positive rate to near zero while still
catching every real card number, because real PANs are Luhn-valid by construction.

Exit codes: 0 = allow, 2 = deny (stderr is shown to Claude).
"""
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

# --- Card field declarations outside SQL ---
#
# SQL is checked for any mention of a card field. Other languages are checked only where a
# field is DECLARED, because the word "card" is all over this repo for good reasons (UI cards,
# the carddigits masking package, the refusal messages).
#
# These pass, on purpose:
#   - calls and functions: carddigits.MaskCardNumbers(x), func HasCardNumber(...)
#   - UI and other names that hold no card data: TripCard, cardColors, cardCount
#   - message constants: CardNumberRefusal = "..." (the name does not end in a card word)
#   - yes/no names that start with has, is, looks or contains: HasCardNumber bool
#   - card words inside comments and strings
#   - the exact (file, name) pairs in ALLOWED_DECLARATIONS
CARD_NAME = re.compile(
    r"(?:(?:card|^cc)(?:number|num|no|pan)s?|cardsecuritycode|cvv2?|cvc2?"
    r"|primaryaccountnumber|^(?:raw)?pan)(?:input|text|value|field|state|raw|str|string)?$"
)
YES_NO_NAME = re.compile(r"^(?:[Hh]as|[Ii]s|[Ll]ooks|[Cc]ontains)(?:[A-Z]|_)")

# Go: a struct field ("CardNumber string", "ID, CVV string"), a typed var, or a struct tag.
GO_FIELD = re.compile(
    r"(?:^|[{;])[ \t]*(?:var[ \t]+)?([A-Za-z_]\w*(?:[ \t]*,[ \t]*[A-Za-z_]\w*)*)[ \t]+"
    r"[*\[\]A-Za-z_][^\s;}`=]*[ \t]*(?=$|[;}`=]|//|/\*)",
    re.MULTILINE,
)
GO_TAG = re.compile(r'\b[A-Za-z_]\w*:"([\w.-]+)')
# Kotlin: val or var, and the wire name in a serialization annotation.
KOTLIN_VALUE = re.compile(r"\b(?:val|var)\s+(?:\w+\.)?`?(\w+)`?")
KOTLIN_WIRE = re.compile(r"@(?:\w+:)?(?:SerialName|JsonNames|SerializedName)\s*\(([^)]*)\)")
# YAML and JSON: a key.
YAML_KEY = re.compile(r"""(?:^|[{,])[ \t]*(?:-[ \t]+)*["']?([\w.-]+)["']?[ \t]*:(?=\s|$)""", re.MULTILINE)
JSON_KEY = re.compile(r'"([\w.-]+)"\s*:')

# The masking test builds a sample number at run time and calls it "pan".
ALLOWED_DECLARATIONS = {
    (
        "mobile/shared/src/commonTest/kotlin/com/storytail/adventures/domain/agent/"
        "AgentNotificationsTest.kt",
        "pan",
    ),
}


def declared_names(rel: str, content: str) -> list[str]:
    """The names a Go, Kotlin, YAML or JSON file declares. Empty for any other file."""
    low = rel.lower()
    if low.endswith(".go"):
        fields = [n.strip() for m in GO_FIELD.finditer(content) for n in m.group(1).split(",")]
        return fields + GO_TAG.findall(content)
    if low.endswith((".kt", ".kts")):
        wire = [n for args in KOTLIN_WIRE.findall(content) for n in re.findall(r'"([^"]+)"', args)]
        return KOTLIN_VALUE.findall(content) + wire
    if low.endswith((".yaml", ".yml")):
        return YAML_KEY.findall(content) + JSON_KEY.findall(content)
    if low.endswith(".json"):
        return JSON_KEY.findall(content)
    return []


def card_declaration(rel: str, content: str) -> str | None:
    """The first declared name that would hold card data, or None."""
    for name in declared_names(rel, content):
        if YES_NO_NAME.match(name) or (rel, name) in ALLOWED_DECLARATIONS:
            continue
        if CARD_NAME.search(re.sub(r"[^a-z0-9]", "", name.lower())):
            return name
    return None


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


def repo_path(path: str, cwd: str) -> str:
    """
    The target as a path from the repo root, so a file is judged the same way whatever folder
    the session started in and whichever worktree the file is in.

    A file outside the repo comes back starting with "..". It is still checked: only the
    EXEMPT_PREFIXES skip the checks, and those only match inside the repo.
    """
    target = os.path.abspath(os.path.join(cwd, path))
    start = os.path.abspath(os.environ.get("CLAUDE_PROJECT_DIR") or cwd)
    root = _git_root(start) or start
    # In a worktree session the root is <main>/.claude/worktrees/<name>. Use <main>, so a
    # file in another worktree is placed correctly too.
    root = re.sub(r"/\.claude/worktrees/[^/]+$", "", root.replace(os.sep, "/")) or "/"
    try:
        rel = os.path.relpath(target, root).replace(os.sep, "/")
    except ValueError:
        return target.replace(os.sep, "/")
    # A worktree is a full checkout one level down (see stack-boundary-guard.py).
    while rel.startswith(".claude/worktrees/") and rel.count("/") >= 3:
        rel = rel.split("/", 3)[3]
    return rel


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

    cwd = payload.get("cwd") or os.getcwd()
    rel = repo_path(path, cwd)
    if rel.startswith(EXEMPT_PREFIXES):
        return 0

    content = (tool_input.get("content") or "") + (tool_input.get("new_string") or "")
    if not content:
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

    match = CARD_FIELD.search(content)
    is_sql = rel.startswith("supabase/migrations/") or rel.lower().endswith(".sql")
    name = match.group() if match and is_sql else card_declaration(rel, content)
    if name:
        print(
            f"Card-data field name '{name}' in {rel} (CLAUDE.md rule 1).\n"
            "The project holds no card data and has no payment vendor: clients pay suppliers "
            "through a pay link. Bringing card fields back needs a new decision from the "
            "owner. See docs/BRD.md section 10 and docs/Data-Model.md section 18.",
            file=sys.stderr,
        )
        return 2

    return 0


if __name__ == "__main__":
    sys.exit(main())
