#!/usr/bin/env python3
"""
Fail CI if Go, Kotlin or the API contract DECLARES a cardholder-data field. CLAUDE.md rule 1.

scan_card_columns.py guards the database. A card field is just as likely to arrive as a struct
field, a json tag, a Kotlin property or a contract property, and this looks there:

  web/**/*.go              struct fields, and the names in json/form/db/... struct tags
  mobile/**/*.kt           val and var names, and @SerialName("...")
  contracts/openapi.yaml   property keys, and parameter names

Declarations only. The word "card" is all over this repo for UI cards, and functions such as
MaskCardNumbers exist to keep card numbers out, so uses, calls, comments and copy are not
scanned. card_names.py decides which names count; nothing is skipped by folder.

Run: python3 .github/scripts/scan_card_fields.py [--self-test]
"""
import pathlib
import re
import subprocess
import sys

import card_names

Found = list[tuple[int, str]]  # (offset, name)

# Safe names the rule would report: (name, path it is safe under). Same rules as the list in
# scan_card_columns.py.
ALLOWED = {
    # A test's local value, built at run time to prove a lock-screen message is masked.
    ("pan", "mobile/shared/src/commonTest/kotlin/com/storytail/adventures/domain/agent/"
            "AgentNotificationsTest.kt"),
}

GO_TOKEN = re.compile(
    r"""
    (?P<comment>//[^\n]*|/\*.*?\*/)
  | (?P<raw>`[^`]*`)
  | (?P<string>"(?:\\.|[^"\\\n])*")
  | (?P<rune>'(?:\\.|[^'\\\n])+')
    """,
    re.DOTALL | re.VERBOSE,
)
GO_TAG = re.compile(r'\b\w+:"([^",]+)')
GO_STRUCT = re.compile(r"\bstruct\s*\{")
GO_FIELD = re.compile(r"[ \t]*((?:[^\W\d]\w*\s*,\s*)*[^\W\d]\w*)[ \t]+[\w*\[(<]")

KT_TOKEN = re.compile(
    r"""
    (?P<comment>//[^\n]*|/\*.*?\*/)
  | (?P<string>\"\"\".*?\"\"\"|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])+')
    """,
    re.DOTALL | re.VERBOSE,
)
KT_PROPERTY = re.compile(r"\b(?:val|var)\s+(?:<[^>\n]*>\s*)?(?:[\w<>?]+\.)*(`[^`\n]+`|\w+)")
KT_DESTRUCTURED = re.compile(r"\b(?:val|var)\s*\(([^)]*)\)")
KT_SERIAL_NAME = re.compile(r'@(?:\w+:)?SerialName\(\s*(?:value\s*=\s*)?"([^"]+)"')

YAML_COMMENT = re.compile(r"(?m)(?:^|(?<=\s))#[^\n]*")
YAML_KEY = re.compile(r"""(?m)(?:^[ \t]*(?:-[ \t]+)*|[{,][ \t]*)(["']?)([\w][\w $-]*)\1[ \t]*:(?=\s|$)""")
YAML_NAME = re.compile(r"""\bname:[ \t]*["']?([\w][\w-]*)""")


def blank(text: str) -> str:
    return re.sub(r"[^\n]", " ", text)


def go_names(source: str) -> Found:
    found: Found = []

    def replace(m: re.Match[str]) -> str:
        if m["raw"] is not None:
            # A raw string is a struct tag when it follows a field's type on the same line.
            # Reading the names out of any raw string shaped like one is simpler and stricter.
            found.extend((m.start() + t.start(1), t.group(1)) for t in GO_TAG.finditer(m.group()))
        return blank(m.group())

    code = GO_TOKEN.sub(replace, source)
    for struct in GO_STRUCT.finditer(code):
        # The body, with anything in nested braces left out: a nested struct is found by its
        # own match, and a func type's body cannot appear here.
        depth, start = 1, struct.end()
        line_start, pos = start, start
        while pos < len(code) and depth:
            ch = code[pos]
            if ch == "{":
                depth += 1
            elif ch == "}":
                depth -= 1
            if (ch in "\n;" or depth == 0) and depth <= 1:
                field = GO_FIELD.match(code, line_start, pos)
                if field:
                    found.extend(
                        (field.start(1) + n.start(), n.group())
                        for n in re.finditer(r"\w+", field.group(1))
                    )
            if ch in "\n;":
                line_start = pos + 1
            pos += 1
    return found


def kotlin_names(source: str) -> Found:
    no_comments = KT_TOKEN.sub(
        lambda m: blank(m.group()) if m["comment"] is not None else m.group(), source
    )
    code = KT_TOKEN.sub(lambda m: blank(m.group()), source)
    found = [(m.start(1), m.group(1)) for m in KT_SERIAL_NAME.finditer(no_comments)]
    found += [(m.start(1), m.group(1).strip("`")) for m in KT_PROPERTY.finditer(code)]
    for m in KT_DESTRUCTURED.finditer(code):
        found += [
            (m.start(1) + n.start(1), n.group(1))
            for n in re.finditer(r"(?:^|,)\s*(\w+)", m.group(1))
        ]
    return found


def yaml_names(source: str) -> Found:
    code = YAML_COMMENT.sub(lambda m: blank(m.group()), source)
    return [(m.start(2), m.group(2)) for m in YAML_KEY.finditer(code)] + [
        (m.start(1), m.group(1)) for m in YAML_NAME.finditer(code)
    ]


READERS = {".go": go_names, ".kt": kotlin_names, ".yaml": yaml_names}


def scan(suffix: str, source: str) -> Found:
    """(line number, name) for every declared card-data name."""
    return sorted(
        (source.count("\n", 0, offset) + 1, name)
        for offset, name in READERS[suffix](source)
        if card_names.is_card_name(name)
    )


SELF_TEST_CAUGHT = [
    (".go", "type T struct {\n\tCardNumber string\n}", "a struct field"),
    (".go", "type T struct {\n\tA, CVV string\n}", "the second name in a field list"),
    (".go", "type T struct {\n\tX *string `json:\"card_number,omitempty\"`\n}", "a json tag"),
    (".go", "type T struct {\n\tIn struct {\n\t\tPan []byte\n\t}\n}", "a nested struct"),
    (".go", "type T struct {\n\tIn struct {\n\t\tA int\n\t}\n\tCvc string\n}", "after a nested struct"),
    (".go", "var x = struct{ SecurityCode string }{}", "a one-line struct"),
    (".go", "var s = \"/*\"\ntype T struct {\n\tCardExpiry string\n}", "after a comment mark in a string"),
    (".kt", "data class T(val cardNumber: String)", "a property"),
    (".kt", 'data class T(@SerialName("primary_account_number") val x: String)', "a serial name"),
    (".kt", "var cvv by remember { mutableStateOf(\"\") }", "a delegated var"),
    (".kt", "val url = \"https://x\"; val pan = 1", "after slashes in a string"),
    (".kt", "val (name, cvv2) = pair", "a destructured name"),
    (".yaml", "properties:\n  cardNumber:\n    type: string", "a property key"),
    (".yaml", "properties: { cvv: { type: string } }", "an inline property key"),
    (".yaml", "- name: card_number\n  in: query", "a parameter name"),
]
SELF_TEST_IGNORED = [
    (".go", "type T struct {\n\tCards []Card\n\tPassportExpiry *string `json:\"passport_expiry\"`\n}", "UI cards"),
    (".go", "type T struct {\n\t// CardNumber is never kept.\n\tA int\n}", "a comment in a struct"),
    (".go", "body := carddigits.MaskCardNumbers(s)\nif HasCardNumber(s) {\n}", "the masking calls"),
    (".go", "const msg = \"Leave out the card number\"", "refusal copy"),
    (".kt", "fun maskCardNumbers(text: String): String = text // cardNumber", "the masking function"),
    (".kt", "val notCard = \"val cardNumber\"\nval welcomeCards = 1\nval span = 2", "UI names"),
    (".yaml", "description: |\n  Never send a card number.\npassportExpiry:\n  type: string", "contract prose"),
]


def self_test() -> int:
    failures = card_names.self_test_failures()
    failures += [f"MISSED {why}" for kind, src, why in SELF_TEST_CAUGHT if not scan(kind, src)]
    failures += [
        f"FALSE+ {why}: {scan(kind, src)}" for kind, src, why in SELF_TEST_IGNORED if scan(kind, src)
    ]
    if scan(".go", "type T struct {\n\tA int\n\tCVV string\n}") != [(3, "CVV")]:
        failures.append("the reported line number is wrong")
    if failures:
        print("::error::scan_card_fields self-test failed. The guard does not do what it claims.")
        for f in failures:
            print(f"  {f}")
        return 1
    print(
        f"scan_card_fields self-test OK: {len(SELF_TEST_CAUGHT)} caught, "
        f"{len(SELF_TEST_IGNORED)} ignored, plus the shared name list."
    )
    return 0


def source_files() -> list[pathlib.Path]:
    out = subprocess.run(
        ["git", "ls-files", "-z", "web/**.go", "mobile/**.kt", "contracts/openapi.yaml"],
        capture_output=True, text=True, check=True,
    ).stdout
    return [pathlib.Path(p) for p in out.split("\0") if p]


def main() -> int:
    if "--self-test" in sys.argv:
        return self_test()

    files = source_files()
    # A pattern that stops matching would otherwise pass forever by reading nothing.
    missing = [s for s in READERS if not any(f.suffix == s for f in files)]
    if missing:
        print(f"::error::No {', '.join(missing)} files found. Run this from the repo root.")
        return 1

    findings, declared = [], 0
    for path in files:
        source = path.read_text(encoding="utf-8")
        declared += len(READERS[path.suffix](source))
        findings += [
            f"{path}:{lineno}: '{name}'"
            for lineno, name in scan(path.suffix, source)
            if not any(name == n and path.as_posix().startswith(under) for n, under in ALLOWED)
        ]
    if findings:
        print("::error::Cardholder-data field declared (CLAUDE.md rule 1).")
        for f in findings:
            print(f"  {f}")
        print("\nThis app never accepts, stores, logs or shows a card number, expiry or security")
        print("code. Clients pay suppliers through a pay link. See docs/BRD.md section 10.")
        return 1

    print(f"Scanned {declared} declared names in {len(files)} files. No cardholder-data fields.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
