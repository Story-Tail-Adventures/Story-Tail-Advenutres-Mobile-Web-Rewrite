#!/usr/bin/env python3
"""
Tests for pan-secret-guard.py. No packages needed:

    python3 .claude/hooks/test_pan_secret_guard.py
    /usr/bin/python3 .claude/hooks/test_pan_secret_guard.py     # 3.9, must pass too

Each case feeds one sample payload to the hook, the way Claude Code does, and checks the exit
code: 2 = blocked, 0 = allowed. Samples use field NAMES only. Never put a card number here,
real or test.
"""
from __future__ import annotations

import json
import os
import subprocess
import sys
import tempfile
import time

HOOK = os.path.join(os.path.dirname(os.path.abspath(__file__)), "pan-secret-guard.py")
BLOCKED, ALLOWED = 2, 0

SQL = "ALTER TABLE t ADD COLUMN cvv text;"
GO_STRUCT = 'type Payment struct {\n\tCardNumber string `json:"card_number"`\n\tCVV        string\n}\n'
GO_TAG_ONLY = 'type Payment struct {\n\tNum string `json:"card_number,omitempty"`\n}\n'
GO_CALLS = (
    'import "storytail/web/internal/domain/carddigits"\n\n'
    "// The card number is masked before it is stored. The cvv is never asked for.\n"
    "func clean(body string) string {\n"
    "\tif carddigits.HasCardNumber(body) {\n"
    "\t\treturn carddigits.MaskCardNumbers(body)\n\t}\n\treturn body\n}\n"
)
GO_NEVER_LIST = 'for _, never := range []string{"card number", "cardNumber", "cvv"} {\n}\n'
GO_REFUSAL = 'const (\n\tCardNumberRefusal = "Please leave card numbers out."\n)\n'
KT_CLASS = "data class Payment(\n    val cardNumber: String,\n    val cvv: String,\n)\n"
KT_SERIAL = '@Serializable\ndata class P(@SerialName("card_number") val number: String)\n'
KT_FORM = 'var cardNumberInput by remember { mutableStateOf("") }\n'
KT_CARD_UI = (
    "@Composable\nfun TripCard(trip: Trip) {\n"
    "    val cardColors = CardDefaults.cardColors()\n    val cardCount = 3\n    Card { }\n}\n"
)
KT_PAN = 'private val pan = withCheckDigit("4")\n'
KT_PAN_TEST = (
    "mobile/shared/src/commonTest/kotlin/com/storytail/adventures/domain/agent/"
    "AgentNotificationsTest.kt"
)

# (what it proves, session folder, target file, text, expected exit code)
CASES = [
    ("control: card column in a migration", "/r", "/r/supabase/migrations/1.sql", SQL, BLOCKED),
    ("mobile/ session, ../supabase target", "/r/mobile", "/r/supabase/migrations/1.sql", SQL, BLOCKED),
    ("mobile/ session, relative ../ target", "/r/mobile", "../supabase/migrations/1.sql", SQL, BLOCKED),
    ("main checkout, target in a worktree", "/r", "/r/.claude/worktrees/w/supabase/migrations/1.sql", SQL, BLOCKED),
    ("worktree session, its own file", "/r/.claude/worktrees/w", "/r/.claude/worktrees/w/supabase/migrations/1.sql", SQL, BLOCKED),
    ("worktree session, a sibling worktree", "/r/.claude/worktrees/w", "/r/.claude/worktrees/v/supabase/migrations/1.sql", SQL, BLOCKED),
    ("worktree inside a worktree", "/r", "/r/.claude/worktrees/w/.claude/worktrees/v/a.sql", SQL, BLOCKED),
    ("dots inside the path", "/r", "/r/docs/../supabase/migrations/1.sql", SQL, BLOCKED),
    ("Go struct with card number and CVV", "/r", "/r/web/internal/pay/pay.go", GO_STRUCT, BLOCKED),
    ("Go json tag alone", "/r", "/r/web/internal/pay/pay.go", GO_TAG_ONLY, BLOCKED),
    ("Go struct on one line", "/r", "/r/web/a.go", "type P struct{ ID, CVV string }", BLOCKED),
    ("Kotlin data class", "/r", "/r/mobile/shared/src/P.kt", KT_CLASS, BLOCKED),
    ("Kotlin @SerialName", "/r", "/r/mobile/shared/src/P.kt", KT_SERIAL, BLOCKED),
    ("Kotlin card form state", "/r", "/r/mobile/shared/src/P.kt", KT_FORM, BLOCKED),
    ("Kotlin script", "/r", "/r/mobile/build.gradle.kts", 'val cvv = "x"', BLOCKED),
    ("YAML key", "/r", "/r/contracts/openapi.yaml", "properties:\n  card_number:\n    type: string\n", BLOCKED),
    ("YML key", "/r", "/r/contracts/a.yml", "cvv: x\n", BLOCKED),
    ("JSON key", "/r", "/r/contracts/a.json", '{"cardNumber": "x"}', BLOCKED),
    ("'pan' in a Kotlin file off the allowed list", "/r", "/r/mobile/shared/src/P.kt", KT_PAN, BLOCKED),
    ("Go that only calls carddigits", "/r", "/r/web/internal/domain/email/email.go", GO_CALLS, ALLOWED),
    ("Go test listing banned words", "/r", "/r/web/internal/handlers/client/pages_test.go", GO_NEVER_LIST, ALLOWED),
    ("Go refusal message constant", "/r", "/r/web/internal/domain/lead/lead.go", GO_REFUSAL, ALLOWED),
    ("Go yes/no field", "/r", "/r/web/a.go", "type R struct {\n\tHasCardNumber bool\n}\n", ALLOWED),
    ("Go account number field", "/r", "/r/web/a.go", "type A struct {\n\tAccNumber string\n}\n", ALLOWED),
    ("UI component named TripCard", "/r", "/r/mobile/shared/src/TripCard.kt", KT_CARD_UI, ALLOWED),
    ("the one allowed 'pan' in a masking test", "/r", "/r/" + KT_PAN_TEST, KT_PAN, ALLOWED),
    ("YAML that mentions cards", "/r", "/r/contracts/a.yaml", "# never a cvv\ndescription: no card numbers here\ncard: x\n", ALLOWED),
    ("prose on a page", "/r", "/r/web/pages/a.html", "<p>Please leave card numbers out.</p>", ALLOWED),
    ("prose files are not read for names", "/r", "/r/notes.md", "card_number, cvv", ALLOWED),
    ("gesture CSS on a page", "/r", "/r/web/pages/a.html", '<div style="touch-action: pan-y">', ALLOWED),
    ("names that only look close", "/r", "/r/web/a.go", "discardNumber, PostcardNo, panel, company, accNumber", ALLOWED),
    ("docs/ session, a subfolder of it", "/r/docs", "/r/docs/a/x.sql", SQL, BLOCKED),
    ("design/ session, a subfolder of it", "/r/design", "/r/design/a/x.sql", SQL, BLOCKED),
    ("worktree path in another letter case", "/r", "/r/.claude/Worktrees/w/supabase/migrations/1.sql", SQL, BLOCKED),
    ("worktree path in capitals, Go file", "/r", "/r/.claude/WORKTREES/w/web/a.go", GO_STRUCT, BLOCKED),
    ("migrations folder in capitals", "/r", "/r/SUPABASE/MIGRATIONS/1.txt", SQL, BLOCKED),
    ("a real skill file", "/r", "/r/.claude/skills/x/SKILL.md", SQL, ALLOWED),
    ("SQL sample in docs", "/r", "/r/docs/sample.sql", SQL, ALLOWED),
    ("skill file inside a worktree", "/r", "/r/.claude/worktrees/w/.claude/skills/x/a.sql", SQL, ALLOWED),
]

# One name list for every file type: each name is tried in each type.
NAMES = (
    "card_number cc_number ccnum card_no card_num cardnum cvv cvv2 cvc cvc2 cc_cvv card_cvv "
    "card_cvc billing_cvv raw_pan card_pan primary_account_number card_security_code "
    "credit_card_number encrypted_pan full_pan pan_number card_verification_value cvv_hash "
    "cvv_code cardNumberEncrypted cardNumberHash credit_card security_code card-number"
).split()
TYPES = {
    "supabase/migrations/1.sql": 'ALTER TABLE t ADD COLUMN "%s" text;',
    "web/a.go": 'v := r.FormValue("%s")',
    "mobile/shared/P.kt": 'put("%s", n)',
    "contracts/a.yaml": "- name: %s",
    "contracts/a.json": '{"required": ["%s"]}',
    "web/pages/pay.html": '<input name="%s">',
    "web/pages/pay.tmpl": '<input name="%s">',
    "web/assets/js/pay.js": 'form.querySelector("[name=" + "%s" + "]")',
    "mobile/iosApp/P.swift": 'let key = "%s"',
    "web/a.ts": 'type P = { "%s": string }',
    "web/a.jsonc": '{"%s": 1}',
    "web/a.toml": '"%s" = 1',
    "web/a.xml": '<field name="%s"/>',
}

# (what it is, target file, text): every one must be blocked.
SHAPES = [
    ("Go CRLF field", "web/a.go", "type P struct {\r\n\tCVV string\r\n}\r\n"),
    ("Go func params", "web/a.go", "func Charge(cardNumber, cvv string) error {"),
    ("Go short assignment", "web/a.go", "cardNumber := x"),
    ("Go untyped var", "web/a.go", 'var cvv = ""'),
    ("Go const", "web/a.go", 'const CVV = "x"'),
    ("Go type", "web/a.go", "type CardNumber string"),
    ("Go channel field", "web/a.go", "type P struct {\n\tCVV chan string\n}"),
    ("Go map key", "web/a.go", 'map[string]string{"cvv": "y"}'),
    ("Go SQL in a string", "web/a.go", "const q = `ALTER TABLE t ADD COLUMN cvv text`"),
    ("Kotlin params without val", "mobile/P.kt", "class P(cardNumber: String)"),
    ("Kotlin destructuring", "mobile/P.kt", "val (cardNumber, cvv) = pair"),
    ("Kotlin backtick name", "mobile/P.kt", "val `card number`: String = x"),
    ("Kotlin other annotation", "mobile/P.kt", '@ColumnInfo(name = "cvv") val code: String'),
    ("Kotlin full annotation path", "mobile/P.kt", '@kotlinx.serialization.SerialName("cvv") val c: String'),
    ("Kotlin field label", "mobile/P.kt", 'label = { Text("Card number") }'),
    ("YAML required list", "contracts/a.yaml", "required:\n  - card_number\n"),
    ("YAML flow list", "contracts/a.yaml", "required: [card_number, x]"),
    ("YAML key with a space", "contracts/a.yaml", "card number: x"),
    ("YAML bare hyphen key", "contracts/a.yaml", "card-number: x"),
    ("JSON key with an escaped letter", "contracts/a.json", '{"card\\u005fnumber": "x"}'),
    ("page: unquoted attribute", "web/pages/a.html", "<input name=card-number>"),
    ("page: autocomplete hint", "web/pages/a.html", '<input autocomplete="cc-number">'),
    ("page: visible label", "web/pages/a.html", "<label>Don't share your\n</label><label>Card number</label>"),
    ("Swift property", "mobile/iosApp/P.swift", "let cardNumber: String"),
]

# (file, old text on disk, old_string, new_string, replace_all, expected exit code)
EDITS = [
    ("a.go", "type P struct {\n\tCardX string\n}\n", "X", "Number", False, BLOCKED),
    ("a.kt", "val cardX: String\nval b: Int\n", "X:", "Number:", False, BLOCKED),
    ("a.html", '<input name="X_number">\n<p>hi</p>\n', "X", "card", False, BLOCKED),
    ("a.go", "a := 1\ncardX := 2\n", "X", "Number", True, BLOCKED),
    ("a.go", "card_DROPnumber := 2\n", "DROP", "", False, BLOCKED),
    ("a.go", "cardNumber := 1\n\nok := 2\n", "ok", "fine", False, ALLOWED),
    ("a.go", "a := 1\n", "not in the file", "b := 2", False, ALLOWED),
    ("a.go", "a := 1\n", "not in the file", "cvv := 2", False, BLOCKED),
    ("missing.go", None, "x", "cvv", False, BLOCKED),
    ("missing.go", None, "x", "y", False, ALLOWED),
]

# An old_string that is not text. The new text must still be checked, on a file that exists.
ODD_OLD = [
    ("a number", 5), ("zero", 0), ("a list", ["x"]), ("an empty list", []),
    ("an object", {"x": 1}), ("an empty object", {}), ("true", True), ("false", False),
    ("null", None),
]

# Text that is slow for a careless pattern. Each is repeated to 200 KB in every file type.
SLOW = [
    "@SerialName(", "a", "A", "aB", "a-", "- ", "{ a ", "; " + " " * 50, "a, ", '"', "`a", "<",
    "//", "#", " ", "\t", "\n", "_", "\\u00", "card", "Card", "pan ", "x: ", "1 ", "0123-",
]


def run(stdin: str, project_dir: str | None = None) -> tuple[int, str]:
    env = {k: v for k, v in os.environ.items() if k != "CLAUDE_PROJECT_DIR"}
    if project_dir:
        env["CLAUDE_PROJECT_DIR"] = project_dir
    done = subprocess.run(
        [sys.executable, HOOK], input=stdin, capture_output=True, text=True, env=env
    )
    return done.returncode, done.stderr


def payload(cwd: str, path: str, text: str, key: str = "content") -> str:
    return json.dumps({"cwd": cwd, "tool_input": {"file_path": path, key: text}})


def main() -> int:
    failures = 0

    def check(name: str, ok: bool, detail: str = "") -> None:
        nonlocal failures
        failures += not ok
        print(f"{'ok  ' if ok else 'FAIL'} {name}{'' if ok else '  ' + detail}")

    for name, cwd, path, text, want in CASES:
        got, _ = run(payload(cwd, path, text))
        check(name, got == want, f"want {want}, got {got}")

    got, _ = run(payload("/r", "/r/web/a.go", GO_STRUCT, key="new_string"))
    check("Edit payloads are checked too", got == BLOCKED, f"got {got}")

    for path, line in TYPES.items():
        passed = [n for n in NAMES if run(payload("/r", "/r/" + path, line % n))[0] != BLOCKED]
        check(f"every card name is blocked in {path}", not passed, f"let through: {passed}")

    for name, path, text in SHAPES:
        got, _ = run(payload("/r", "/r/" + path, text))
        check(name, got == BLOCKED, f"got {got}")

    with tempfile.TemporaryDirectory() as folder:
        for name, before, old, new, every, want in EDITS:
            target = os.path.join(folder, name)
            if before is not None:
                with open(target, "w", encoding="utf-8") as handle:
                    handle.write(before)
            edit = {"file_path": target, "old_string": old, "new_string": new, "replace_all": every}
            got, _ = run(json.dumps({"cwd": folder, "tool_input": edit}))
            check(f"Edit of {name}: {old!r} to {new!r}", got == want, f"want {want}, got {got}")

        target = os.path.join(folder, "odd.sql")
        with open(target, "w", encoding="utf-8") as handle:
            handle.write("SELECT 1;\n")
        for label, old in ODD_OLD:
            for new, want in ((SQL, BLOCKED), ("SELECT 2;", ALLOWED)):
                edit = {"file_path": target, "old_string": old, "new_string": new}
                got, _ = run(json.dumps({"cwd": folder, "tool_input": edit}))
                check(f"old_string is {label}, new text {new!r}", got == want, f"want {want}, got {got}")

    for path in TYPES:
        worst, culprit = 0.0, ""
        for piece in SLOW:
            text = piece * (200_000 // len(piece))
            began = time.monotonic()
            run(payload("/r", "/r/" + path, text))
            took = time.monotonic() - began
            if took > worst:
                worst, culprit = took, piece
        check(f"200 KB worst case under 1 s in {path} ({worst:.2f} s)", worst < 1, repr(culprit))

    # A real folder with a .git entry, so the walk up to the repo root is covered.
    with tempfile.TemporaryDirectory() as repo:
        os.makedirs(os.path.join(repo, ".git"))
        mobile = os.path.join(repo, "mobile")
        os.makedirs(mobile)
        target = os.path.join(repo, "supabase", "migrations", "1.sql")
        skill = os.path.join(repo, ".claude", "skills", "x", "a.sql")
        for label, project in (("", None), (" (project dir set)", repo)):
            got, _ = run(payload(mobile, target, SQL), project)
            check("repo root found from mobile/" + label, got == BLOCKED, f"got {got}")
            got, _ = run(payload(mobile, skill, SQL), project)
            check("skill file from mobile/" + label, got == ALLOWED, f"got {got}")

    for name, text in (("not JSON", "{oops"), ("JSON, wrong shape", "[1]")):
        got, err = run(text)
        lines = err.strip().splitlines()
        check(
            f"unreadable payload ({name}): allowed, one warning line",
            got == ALLOWED and len(lines) == 1 and "pan-secret-guard" in lines[0],
            f"exit {got}, {len(lines)} stderr lines",
        )

    _, err = run(payload("/r", "/r/supabase/migrations/1.sql", SQL))
    check("message does not suggest a payment vendor", "PaymentMethod" not in err and bool(err))

    print(f"python {sys.version.split()[0]}", end="")
    print(f"\n{failures} failed" if failures else "\nall passed")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
