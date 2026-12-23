# `.claude/` — project agents, skills, hooks, and settings

Everything in here is committed. These are project artifacts, not personal preferences:
they are how the team teaches Claude what "good" looks like in this codebase. Review them
in PRs and prune them when they stop earning their place.

The one exception is `settings.local.json`, which is gitignored for machine-specific
overrides.

## Layout

```
.claude/
├── README.md                   ← this file
├── settings.json               ← permissions allowlist + hook wiring
├── launch.json                 ← dev-server config for the browser preview
├── agents/
│   ├── mobile-reviewer.md      ← reviews mobile/    (KMP, Compose Multiplatform)
│   ├── supabase-reviewer.md    ← reviews supabase/  (Edge Functions, migrations, RLS)
│   └── brand-voice-reviewer.md ← reviews user-facing copy against Design-System §2
├── hooks/
│   ├── stack-boundary-guard.py ← blocks Kotlin in web/, React in mobile/, etc.
│   ├── pan-secret-guard.py     ← blocks card numbers, card field names and Stripe secret keys
│   └── test_pan_secret_guard.py ← tests for the hook above
└── skills/
    ├── new-screen/             ← implement a Screen Inventory screen
    ├── new-entity/             ← add a Data Model entity end-to-end
    ├── new-go-endpoint/        ← scaffold a Go API handler with audit + auth pre-wired
    ├── db-migrate/             ← create, apply, verify a migration; regenerate types
    ├── rls-policy/             ← author and TEST Row-Level Security policies
    ├── audit-pci/              ← check whether a change touches PCI scope
    ├── run-vulnerability-scan/ ← plan an outside scan of the live site
    └── sync-design-handoff/    ← refresh design/source-prototype/ from the handoff URL
```

## The three reviewers are stack-scoped on purpose

`web/`, `mobile/`, and `supabase/` are hard directory boundaries (CLAUDE.md rule 7), and
each has its own idioms and its own failure modes. A generic reviewer knows none of them.
Each agent declines work outside its tree and points at the right sibling.

Run them on a diff *after* finishing a unit of work — not mid-edit, when files are expected
to be broken. Don't have the same session that wrote the code review it; spawn the agent so
it starts with a clean context.

## Hooks

Both are `PreToolUse` on `Write|Edit`, which matters: `PostToolUse` runs after the write has
already landed, so it can only complain. Exit code 2 denies the call.

They enforce the two CLAUDE.md rules that are fully mechanical:

- **rule 7** (stack boundaries) — the most checkable rule in the file, otherwise caught only
  by post-hoc review.
- **rule 1** (no PANs) — the one rule where a mistake is a compliance incident rather than a
  bug. It Luhn-checks candidate digit runs rather than matching "16 digits", which is what
  keeps it from firing on timestamps and IDs. `.claude/`, `docs/` and `design/` are exempt,
  since the PCI skill and the reviewer checklists necessarily contain the very strings it
  looks for.

  It also blocks card field names (card number, CVV and the like) in SQL, code, config and page
  templates, `.html` and `.tmpl` included. One name list serves every file type, and case and
  separators do not matter. The checked types, the names it lets through on purpose and the few
  allowed test files are listed at the top of the hook. Prose files such as `.md` are not
  checked for names.

  An Edit is checked as the full lines it changes. Paths are read from the repo root, so a file
  in `.claude/worktrees/<name>/` is checked like the same file in the main tree.

  After changing the hook, run its tests on both Pythons. The Mac's own is 3.9, and a hook that
  cannot start does not block anything:

  ```bash
  python3 .claude/hooks/test_pan_secret_guard.py
  /usr/bin/python3 .claude/hooks/test_pan_secret_guard.py
  ```

### What the card data hook cannot catch

- **Files written by a shell command** (a heredoc, `tee`, `sed -i`). The hook runs on Write and
  Edit only.
- **Names that hide what they hold**, such as a plain `number` field, or a name built from
  pieces.
- **Card names with an ending it does not know**, such as `cardNumberDigits`, `CardNumberV2`,
  `card_number_full` and `cvvNumber`. `customerPan` and `cardCode` pass too.
- **Names that look like a check or a test**, such as `HasCardNumber`, `isCardNumber`,
  `findCardNumber` and `TestCardNumber`. They pass on purpose, because the masking code uses names
  like these. They pass even when the field holds text.
- **Names in file types it does not check**, such as `.css`, `.csv`, `.py`, `.sh`, `.md`, `.txt`,
  `.xcconfig` and `.pbxproj`, or a copy named like `pay.go.bak`.
- **Look-alike letters**, such as a Cyrillic letter inside `cvv`.
- **Names on a line it takes for a comment.** Code after a `// */` that closes a block comment is
  skipped. So is a line that starts with `//` inside a Go raw string.
- **The rest of the line, in some Edits.** Only the new text is checked when the file is over
  20 MB, or when the old text spans lines that have Windows line endings.
- **Other payload shapes.** It does not read an `edits` list or a notebook edit. If it cannot read
  the payload at all, it lets the write through and prints a warning.

The hook is a helper that catches mistakes early. It is not a gate. The PCI guard job in CI is the
gate, and only for these three things:

- **Card numbers** in tracked text files. It skips `docs/`, `design/`, `.claude/`, `.github/`, lock
  files and generated contract types.
- **Stripe secret keys** anywhere in the tree. It does not look for other kinds of keys.
- **Card column names** from a short list, in the SQL files under `supabase/migrations/`.

On this branch, no CI scan looks for card field names in Go, Kotlin, page templates or the API
contract. Read those changes by eye.

Test a hook directly by piping it the payload shape Claude Code sends:

```bash
echo '{"cwd":"'"$PWD"'","tool_input":{"file_path":"'"$PWD"'/web/Foo.kt","content":"x"}}' \
  | python3 .claude/hooks/stack-boundary-guard.py; echo "exit=$?"
```

Deliberately *not* hooked: format-on-write (no formatter config is agreed yet, so it would
churn every diff), typecheck-on-write and Gradle-on-write (mid-edit files are supposed to be
broken, and the reviewers run these at the right granularity).

## Permissions

`settings.json` allowlists the read-only and routine commands this project runs constantly,
so they don't prompt. Choices worth knowing:

- `supabase db reset` is in **ask**, not deny. It is the primary local dev loop, so denying
  it outright would be constant friction — but it wipes and reseeds the database, so it
  should never happen silently.
- `supabase db push`, `link`, and `functions deploy` are hard **deny**, and so are
  `vercel` and `gh release`. Not merely because they touch a remote — because CI owns the
  remote path now. Supabase's GitHub integration applies migrations and deploys functions on
  merge to `production`; `.github/workflows/deploy.yml` deploys the frontend and cuts the
  release. A human or agent running any of these from a laptop is racing that, against a
  database whose migrations are forward-only.
- `git push` is in **ask**. `git commit` is allowed, since a commit stays on the laptop.
- The Supabase MCP server in `.mcp.json` is read-only and tied to one project. Its tools that
  change the hosted project are **deny**. `execute_sql` is **ask**, because reading with a
  prompt is useful.
- `find` with `-delete` is **deny**. `find` with `-exec`, `-execdir` or `-ok` is **ask**.
- The Read tool is **deny** on `.env` files, keys, keystores and service account files. Shell
  commands that name an `.env` file or `local.properties` are **ask**, because the same words
  turn up in harmless commands (the `.example` files, a search through `docs/`). `cat`,
  `head`, `tail`, `less` and `diff` on `.pem` and `.key` files are **deny**.
- Bash rules match the text of a command. They are speed bumps, not a wall.
- Gradle entries are per-task, never `Bash(./gradlew:*)` — a blanket allow would cover
  `publish` and any task added later.

## Adding a skill

```markdown
---
name: skill-name
description: One line. This is what Claude matches on for autonomous invocation, so name the
  trigger phrases a person would actually type.
---

# Skill Name

## Purpose
## When to use
## Procedure
## What this skill never does
```

That last section does more work than it looks like — it's where the project's hard-won
"don't do the obvious thing here, because X" lives.
