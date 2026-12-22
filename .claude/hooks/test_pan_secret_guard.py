#!/usr/bin/env python3
"""
Tests for pan-secret-guard.py. No packages needed:

    python3 .claude/hooks/test_pan_secret_guard.py

Each case feeds one sample payload to the hook, the way Claude Code does, and checks the exit
code: 2 = blocked, 0 = allowed. Samples use field NAMES only. Never put a card number here,
real or test.
"""
import json
import os
import subprocess
import sys
import tempfile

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
    ("Go test listing banned words", "/r", "/r/web/a_test.go", GO_NEVER_LIST, ALLOWED),
    ("Go refusal message constant", "/r", "/r/web/internal/domain/lead/lead.go", GO_REFUSAL, ALLOWED),
    ("Go yes/no field", "/r", "/r/web/a.go", "type R struct {\n\tHasCardNumber bool\n}\n", ALLOWED),
    ("Go account number field", "/r", "/r/web/a.go", "type A struct {\n\tAccNumber string\n}\n", ALLOWED),
    ("UI component named TripCard", "/r", "/r/mobile/shared/src/TripCard.kt", KT_CARD_UI, ALLOWED),
    ("the one allowed 'pan' in a masking test", "/r", "/r/" + KT_PAN_TEST, KT_PAN, ALLOWED),
    ("YAML and JSON that mention cards", "/r", "/r/contracts/a.yaml", "description: no cvv here\ncard: x\n", ALLOWED),
    ("a real skill file", "/r", "/r/.claude/skills/x/SKILL.md", SQL, ALLOWED),
    ("SQL sample in docs", "/r", "/r/docs/sample.sql", SQL, ALLOWED),
    ("skill file inside a worktree", "/r", "/r/.claude/worktrees/w/.claude/skills/x/a.sql", SQL, ALLOWED),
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

    print(f"\n{failures} failed" if failures else "\nall passed")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
