#!/usr/bin/env python3
"""
Fail CI if Go, Kotlin, a page or the API contract names a cardholder-data field. CLAUDE.md rule 1.

scan_card_columns.py guards the database. A card field is just as likely to arrive as a struct
field, a form key or an input on a page, and this looks there:

  web/**/*.go              struct fields, the names in json/form/db/... struct tags, and quoted
                           strings that are a card name and nothing else (form reads, map keys,
                           RPC argument names)
  mobile/**/*.kt           val and var names, @SerialName("..."), and the same quoted strings
  web/pages/**/*.html      name, id, for and autocomplete values, cc-number and its family too
  contracts/openapi.yaml   property keys, and parameter names

The word "card" is all over this repo for UI cards, and functions such as MaskCardNumbers exist
to keep card numbers out, so calls, comments and sentences are not scanned. card_names.py decides
which names count; nothing is skipped by folder.

What it cannot see:
  - Go: local variables, parameters, constants, type names, struct tags in double quotes, and
    the name of a field whose type is a struct written in place over several lines
  - a key inside a longer string, such as a JSON body, a query, or HTML written in Go; one built
    from pieces; or one inside a Kotlin string template
  - Kotlin parameters without val or var, enum entries and type names
  - a type named for a card whose fields have plain names (Number, Code)
  - page text and labels, other attributes, and anything web/assets/js adds
  - the contract's `required` and `enum` lists, path parameters, and values over several lines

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
    # Tests that render the traveler pages and fail if one of these words is on them.
    ("card number", "web/internal/handlers/client/pages_test.go"),
    ("cardNumber", "web/internal/handlers/client/pages_test.go"),
    ("cvv", "web/internal/handlers/client/pages_test.go"),
    ("card number", "web/internal/handlers/client/trip_test.go"),
    ("cvv", "web/internal/handlers/client/trip_test.go"),
    # Spots the API's card refusal so the page can empty the box, and the test that the note shows.
    ("card number", "web/internal/web/draft.go"),
    ("card number", "web/internal/handlers/public/carddraft_test.go"),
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

HTML_COMMENT = re.compile(r"<!--.*?-->", re.DOTALL)
HTML_ATTRIBUTE = re.compile(
    r"""(?<![\w:-])(?:name|id|for|autocomplete)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+))""",
    re.IGNORECASE,
)

# A quoted key or value is read whole, so a hash inside it does not start a comment. The quote
# has to open one (after a colon, comma, bracket, dash or line start), or an apostrophe in prose
# would pair up with the next one.
YAML_COMMENT = re.compile(
    r"""(?mx)
    (?P<quoted>(?:^|[:,\[{-])[ \t]*(?:"(?:\\.|[^"\\\n])*"|'(?:''|[^'\n])*'))
  | (?P<comment>(?:^|(?<=\s))\#[^\n]*)
    """
)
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


def html_names(source: str) -> Found:
    code = HTML_COMMENT.sub(lambda m: blank(m.group()), source)
    return [
        (m.start(m.lastindex) + value.start(), value.group())
        for m in HTML_ATTRIBUTE.finditer(code)
        # autocomplete takes a list ("section-pay cc-number"), and so does an output's for.
        for value in re.finditer(r"\S+", m.group(m.lastindex))
    ]


def yaml_names(source: str) -> Found:
    code = YAML_COMMENT.sub(
        lambda m: m.group() if m["comment"] is None else blank(m.group()), source
    )
    return [(m.start(2), m.group(2)) for m in YAML_KEY.finditer(code)] + [
        (m.start(1), m.group(1)) for m in YAML_NAME.finditer(code)
    ]


READERS = {".go": go_names, ".kt": kotlin_names, ".html": html_names, ".yaml": yaml_names}
STRINGS = {".go": GO_TOKEN, ".kt": KT_TOKEN}


def quoted_strings(suffix: str, source: str) -> Found:
    """The text of every string literal, for the languages that read fields by a string key."""
    if suffix not in STRINGS:
        return []
    return [
        (m.start(), m.group().strip("\"`"))
        for m in STRINGS[suffix].finditer(source)
        if m.group()[0] in "\"`"
    ]


def scan(suffix: str, source: str) -> Found:
    """(line number, name) for every card-data name."""
    found = [f for f in READERS[suffix](source) if card_names.is_card_name(f[1])]
    found += [f for f in quoted_strings(suffix, source) if card_names.is_card_key(f[1])]
    return sorted({(source.count("\n", 0, offset) + 1, name) for offset, name in found})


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
    (".yaml", 'properties: { note: { description: "a #b" }, cvv: { type: string } }',
     "a key after a quoted value that holds a hash"),
    (".yaml", "properties: { note: { description: 'a #b' }, cvv: { type: string } }",
     "a key after a single-quoted value that holds a hash"),
    (".yaml", "properties:\n  card_last4: { type: string }", "the last four"),
    (".go", 'n := r.FormValue("card_number")', "a form read"),
    (".go", 'm := map[string]any{"cvv": v}', "a map key"),
    (".go", 'args.Set("p_card_token", v)', "an RPC argument"),
    (".go", "n := r.FormValue(`Card-Number`)", "a form read with a raw string"),
    (".go", "type T struct {\n\tCardBrand string\n}", "a card fact in a struct"),
    (".kt", 'put("card_number", x)', "a Kotlin map key"),
    (".kt", 'val m = mapOf("""cardLast4""" to x)', "a triple-quoted key"),
    (".html", '<input type="text" name="card_number">', "an input name"),
    (".html", "<label for='cardNumber'>", "a label's for, single quotes"),
    (".html", "<input id=cvv>", "an id without quotes"),
    (".html", '<input name="x" autocomplete="section-pay cc-csc">', "an autofill hint in a list"),
    (".html", '<input name="x" autocomplete="cc-name">', "the holder's name from autofill"),
]
SELF_TEST_IGNORED = [
    (".go", "type T struct {\n\tCards []Card\n\tPassportExpiry *string `json:\"passport_expiry\"`\n}", "UI cards"),
    (".go", "type T struct {\n\t// CardNumber is never kept.\n\tA int\n}", "a comment in a struct"),
    (".go", "body := carddigits.MaskCardNumbers(s)\nif HasCardNumber(s) {\n}", "the masking calls"),
    (".go", "const msg = \"Leave out the card number\"", "refusal copy"),
    (".kt", "fun maskCardNumbers(text: String): String = text // cardNumber", "the masking function"),
    (".kt", "val notCard = \"val cardNumber\"\nval welcomeCards = 1\nval span = 2", "UI names"),
    (".yaml", "description: |\n  Never send a card number.\npassportExpiry:\n  type: string", "contract prose"),
    (".yaml", "a: 1 # cvv: never\nb: don't # cvv: never\nc: 'x' # cvv: never", "contract comments"),
    (".go", 'x := "Leave the card number out."\ny := "card"\n// "cvv"', "copy, a UI word, a comment"),
    (".html", '<div id="advisor-card" class="card-number" data-name="cvv"><!-- <input name="cvv"> -->',
     "a UI card, other attributes and a comment"),
    (".html", '<input name="email" autocomplete="email"><p>Leave the card number out.</p>', "page copy"),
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
        ["git", "ls-files", "-z",
         "web/**.go", "mobile/**.kt", "web/pages/**.html", "contracts/openapi.yaml"],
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

    findings, read = [], 0
    for path in files:
        source = path.read_text(encoding="utf-8")
        read += len(READERS[path.suffix](source)) + len(quoted_strings(path.suffix, source))
        findings += [
            f"{path}:{lineno}: '{name}'"
            for lineno, name in scan(path.suffix, source)
            if not any(name == n and path.as_posix().startswith(under) for n, under in ALLOWED)
        ]
    if findings:
        print("::error::Cardholder-data field named (CLAUDE.md rule 1).")
        for f in findings:
            print(f"  {f}")
        print("\nThis app never accepts, stores, logs or shows a card number, expiry or security")
        print("code. Clients pay suppliers through a pay link. See docs/BRD.md section 10.")
        return 1

    print(f"Scanned {read} names and strings in {len(files)} files. No cardholder-data fields.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
