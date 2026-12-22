#!/usr/bin/env python3
"""
Fail CI if SQL names a cardholder-data column or creates a card table. CLAUDE.md rule 1.

Reads every .sql file under supabase/ (migrations, seed, tests) and reports:
  - any name card_names.py calls card data, the last four, brand, token and holder included;
  - CREATE TABLE for a table that is a card store by its own name (CARD_STORES).

The naive version of this, `grep -i 'cvv' supabase/migrations/`, fires on the initial
migration's own documentation:

    COMMENT ON TABLE payment_card IS 'Tokenized cards only. NEVER store PAN, CVV, ...'

That comment states the rule; it does not break it. A guard that fails on the text describing
the policy is a guard people delete, so comments and prose strings are blanked before the scan.

What is NOT blanked, because a column can hide in each:
  - dollar-quoted blocks (`DO $$ ... $$`, function bodies). Their own comments and strings are.
  - a string that holds DDL, such as EXECUTE 'ALTER TABLE ...'.
  - a string that is one bare name, such as the key in jsonb_build_object('...', x).

Comments and strings are read in one pass, left to right. Doing one and then the other lets an
apostrophe in a comment, or two dashes in a string, hide the code after it.

What it cannot see: plain columns such as `number` or `last4` in a table with an ordinary name; a
table renamed into a card store; a name put together from pieces or written with Unicode escapes;
a key inside a JSON literal or a JSON path; the names in a string of SQL, unless that string adds
or renames a column or creates or alters a table; and SQL that lives outside .sql files.

Run: python3 .github/scripts/scan_card_columns.py [--self-test]
"""
import pathlib
import re
import subprocess
import sys

import card_names

# Safe names that the rule would report: (name, path it is safe under). Keep it short, and only
# add a name that guards against card numbers or never leaves a test.
ALLOWED = {
    # The function that spots a card number, and the CHECK constraints that call it.
    ("text_has_card_digits", "supabase/"),
    ("payment_milestone_no_card_digits", "supabase/"),
    ("lead_no_card_digits", "supabase/"),
    ("lead_message_no_card_digits", "supabase/"),
    # A test's local variable, built at run time to prove those constraints refuse it.
    ("v_pan", "supabase/tests/rls_leads.sql"),
    # History. The card table and the two agent_trip_overview columns that read it came in with
    # these migrations and were dropped by 20261021120000_supplier_pay_links.sql. An applied
    # migration is never edited, so each name is allowed in the file that has it and no other.
    ("payment_card", "supabase/migrations/20260514120000_initial.sql"),
    ("card_last4", "supabase/migrations/20260926120000_agent_trip_detail_read_surface.sql"),
    ("card_brand", "supabase/migrations/20260926120000_agent_trip_detail_read_surface.sql"),
    ("card_last4", "supabase/migrations/20261001100000_trip_refund_status.sql"),
    ("card_brand", "supabase/migrations/20261001100000_trip_refund_status.sql"),
}

# Tables that hold cards whatever their columns are called.
CARD_STORES = {
    "card", "cards", "payment_card", "payment_cards", "stored_card", "stored_cards",
    "card_vault", "card_vaults", "payment_method", "payment_methods",
}


def allowed(name: str, path: str) -> bool:
    return any(name == n and path.startswith(under) for n, under in ALLOWED)

TOKEN = re.compile(
    r"""
    (?P<block>/\*.*?\*/)
  | (?P<line>--[^\n]*)
  | (?P<ident>"(?:[^"]|"")*")
  | (?P<estring>\b[eE]'(?:[^'\\]|\\.|'')*')
  | (?P<string>'(?:[^']|'')*')
  | (?P<dollar>\$(?P<tag>(?:[A-Za-z_]\w*)?)\$(?P<body>.*?)\$(?P=tag)\$)
    """,
    re.DOTALL | re.VERBOSE,
)
DDL = re.compile(
    r"\b(add\s+column|create\s+(?:\w+\s+)?table|alter\s+table|rename\s+column)\b", re.IGNORECASE
)
BARE_NAME = re.compile(r"[A-Za-z_][\w-]*")
NAME = re.compile(r'"(?:[^"]|"")*"|[A-Za-z_]\w*')
CREATE_TABLE = re.compile(
    r"""\bcreate\s+(?:(?:global|local|temp|temporary|unlogged|foreign)\s+)*table\s+
        (?:if\s+not\s+exists\s+)?
        (?:(?:"[^"]+"|\w+)\s*\.\s*)?      # the schema
        (?P<table>"[^"]+"|\w+)""",
    re.IGNORECASE | re.VERBOSE,
)


def blank(text: str) -> str:
    return re.sub(r"[^\n]", " ", text)


def strip_non_code(sql: str) -> str:
    """Blank comments and prose strings, keeping every offset and line number."""

    def replace(m: re.Match[str]) -> str:
        text = m.group()
        if m["block"] is not None or m["line"] is not None:
            return blank(text)
        if m["ident"] is not None:
            return text
        if m["dollar"] is not None:
            # On its own, so an odd apostrophe inside the block cannot reach past its end.
            fence = " " * (len(m["tag"]) + 2)
            return fence + strip_non_code(m["body"]) + fence
        start = text.index("'") + 1
        body = text[start:-1]
        if DDL.search(body):
            # Its own quotes are doubled; the names in it are what matter.
            return " " * start + body.replace("'", " ") + " "
        if BARE_NAME.fullmatch(body):
            return " " * start + body + " "
        return blank(text)

    return TOKEN.sub(replace, sql)


def scan(sql: str) -> list[tuple[int, str]]:
    """(line number, name) for every card-data name and card table in the SQL."""
    code = strip_non_code(sql)
    found = {
        (m.start(), m.group().strip('"'))
        for m in NAME.finditer(code)
        if card_names.is_card_name(m.group().strip('"'))
    }
    found |= {
        (m.start("table"), m["table"].strip('"'))
        for m in CREATE_TABLE.finditer(code)
        if m["table"].strip('"').lower() in CARD_STORES
    }
    return [(code.count("\n", 0, offset) + 1, name) for offset, name in sorted(found)]


SELF_TEST_CAUGHT = [
    ("ALTER TABLE t ADD COLUMN card_number text;", "a plain column"),
    ("ALTER TABLE t ADD COLUMN client_card_number text;", "a prefix"),
    ("ALTER TABLE t ADD COLUMN card_number_enc bytea;", "a suffix"),
    ("ALTER TABLE t ADD COLUMN cvv2 text;", "a trailing digit"),
    ('CREATE TABLE t ("Card Number" text);', "a quoted name with a space"),
    ("DO $$ BEGIN ALTER TABLE t ADD COLUMN card_number text; END $$;", "inside a DO block"),
    ("DO $x$ BEGIN ALTER TABLE t ADD COLUMN pan text; END $x$;", "inside a tagged block"),
    ("-- it's\nALTER TABLE t ADD COLUMN cvv text; -- isn't", "between two apostrophes in comments"),
    ("SELECT '--'; ALTER TABLE t ADD COLUMN cvv text;", "after dashes in a string"),
    ("SELECT $$don't$$; ALTER TABLE t ADD COLUMN cvv text; SELECT 'x';", "after an odd quote in a block"),
    (r"SELECT E'it\'s'; ALTER TABLE t ADD COLUMN cvv text; SELECT 'x';", "after an escaped quote"),
    ("DO $$ BEGIN EXECUTE 'ALTER TABLE t ADD COLUMN security_code text'; END $$;", "inside EXECUTE"),
    ("SELECT jsonb_build_object('card_expiry', x);", "a jsonb key"),
    ("ALTER TABLE t ADD COLUMN card_last4 char(4);", "the last four"),
    ("ALTER TABLE t ADD COLUMN card_token text;", "a token"),
    ("ALTER TABLE t ADD COLUMN cardholder_name text;", "the holder's name"),
    ("CREATE TABLE payment_card (id uuid, number text);", "a card table with plain columns"),
    ('create table if not exists public."cards" (id uuid);', "a card table, quoted, with a schema"),
    ("CREATE UNLOGGED TABLE Stored_Card (id uuid);", "an unlogged card table"),
    ("CREATE /* x */ TABLE card_vault AS SELECT 1;", "a card table made from a query"),
    ("DO $$ BEGIN EXECUTE 'CREATE TABLE payment_method (id uuid)'; END $$;", "a card table in EXECUTE"),
]
SELF_TEST_IGNORED = [
    ("COMMENT ON TABLE t IS 'NEVER store PAN, CVV or a card number';", "the rule, in a comment string"),
    ("-- never store a PAN or CVV\nSELECT 1;", "the rule, in a line comment"),
    ("/* cvv */ SELECT 1;", "the rule, in a block comment"),
    ("DO $$ BEGIN -- no cvv here\n RAISE EXCEPTION 'no card number, please'; END $$;", "prose in a block"),
    ("SELECT cardinality(a), passport_expiry, client_advisor_card FROM t;", "names that only look close"),
    ("ALTER TABLE t ADD CONSTRAINT t_ok CHECK (NOT text_is_masked(note));", "ordinary DDL"),
    ("DROP TABLE payment_card; SELECT card, payment_method_kind FROM t;", "dropping one, and UI words"),
    ("CREATE TABLE payment_milestone (id uuid); CREATE TABLE welcome_card (id uuid);", "other tables"),
]


def self_test() -> int:
    failures = card_names.self_test_failures()
    failures += [f"MISSED {why}" for sql, why in SELF_TEST_CAUGHT if not scan(sql)]
    failures += [f"FALSE+ {why}: {scan(sql)}" for sql, why in SELF_TEST_IGNORED if scan(sql)]
    if scan("\n\nALTER TABLE t ADD COLUMN cvv text;") != [(3, "cvv")]:
        failures.append("the reported line number is wrong")
    if failures:
        print("::error::scan_card_columns self-test failed. The guard does not do what it claims.")
        for f in failures:
            print(f"  {f}")
        return 1
    print(
        f"scan_card_columns self-test OK: {len(SELF_TEST_CAUGHT)} caught, "
        f"{len(SELF_TEST_IGNORED)} ignored, plus the shared name list."
    )
    return 0


def sql_files() -> list[pathlib.Path]:
    out = subprocess.run(
        ["git", "ls-files", "-z", "supabase"], capture_output=True, text=True, check=True
    ).stdout
    return [pathlib.Path(p) for p in out.split("\0") if p.endswith(".sql")]


def main() -> int:
    if "--self-test" in sys.argv:
        return self_test()

    files = sql_files()
    if not files:
        print("::error::No SQL files found. Run this from the repo root.")
        return 1

    findings = [
        f"{path}:{lineno}: '{name}'"
        for path in files
        for lineno, name in scan(path.read_text(encoding="utf-8"))
        if not allowed(name, path.as_posix())
    ]
    if findings:
        print("::error::Cardholder-data name or card table in SQL (CLAUDE.md rule 1).")
        for f in findings:
            print(f"  {f}")
        print("\nThis app never accepts, stores, logs or shows a card number, expiry or security")
        print("code. Clients pay suppliers through a pay link. See docs/BRD.md section 10.")
        return 1

    print(f"Scanned {len(files)} SQL file(s): migrations, seed and tests. No cardholder-data names.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
