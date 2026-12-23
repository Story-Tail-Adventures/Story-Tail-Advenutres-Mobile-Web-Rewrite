#!/usr/bin/env python3
"""
PreToolUse guard for CLAUDE.md rule 7: stack directories are hard boundaries.

Kotlin lives in mobile/, React lives in web/, Deno backend lives in supabase/, Go lives in
web/ (the Go web app and API, docs/GO-MIGRATION.md), shared API types live in contracts/.
Cross-contamination is the one project rule that is fully mechanical to check, and today it
is caught only by post-hoc review.

GO-MIGRATION Phase 6 deleted Next.js and renamed web/ to web/, so web/ is the GO rule's
prefix in the same commit, or every Go write after the rename is denied.

PreToolUse, not PostToolUse: PostToolUse runs after the write has already happened, so it
can only complain. Exit code 2 here denies the call before the file is touched.

Exit codes: 0 = allow, 2 = deny (stderr is shown to Claude).
"""
from __future__ import annotations

import json
import os
import sys

# (extension, allowed path prefixes, message)
RULES = [
    (
        (".kt", ".kts"),
        ("mobile/", "contracts/kotlin/", "design/compose-theme/"),
        "Kotlin belongs under mobile/ (or contracts/kotlin/ for generated types).",
    ),
    (
        (".tsx", ".jsx"),
        ("design/source-prototype/", "design/web-tokens/"),
        "React/JSX has no home in this repo any more: web/ was the Next app and Phase 6\n"
        "deleted it. The only .tsx left is the design prototype, which is reference, not\n"
        "shipped code. A new screen is a Go page under web/ (see the new-go-endpoint and\n"
        "new-screen skills).",
    ),
    (
        (".swift",),
        ("mobile/",),
        "Swift belongs under mobile/iosApp/.",
    ),
    (
        # endswith, so "go.mod" also matches "web/go.mod" and a stray root-level "go.mod".
        (".go", "go.mod", "go.sum", "go.work", "go.work.sum"),
        ("web/",),
        "Go belongs under web/ (the Go web app and API; see docs/GO-MIGRATION.md).",
    ),
]


def _git_root(start: str) -> str | None:
    """Walk up for a .git directory. Used when CLAUDE_PROJECT_DIR is not set."""
    current = os.path.abspath(start)
    while True:
        if os.path.exists(os.path.join(current, ".git")):
            return current
        parent = os.path.dirname(current)
        if parent == current:
            return None
        current = parent


def main() -> int:
    try:
        payload = json.load(sys.stdin)
    except Exception:
        return 0  # Never block on a parse failure.

    path = (payload.get("tool_input") or {}).get("file_path") or ""
    if not path:
        return 0

    # Relative to the REPO ROOT, not the session's cwd. Getting this wrong inverts the
    # guard: a session rooted at mobile/ writing a correct mobile/shared/....kt path sees it
    # relativized to shared/....kt, which fails the `mobile/` prefix test and is denied —
    # so the rule blocks exactly the writes it exists to permit. That cost a batch of
    # subagents their Write tool, and each one worked around it with a shell heredoc.
    root = (
        os.environ.get("CLAUDE_PROJECT_DIR")
        or _git_root(payload.get("cwd") or os.getcwd())
        or payload.get("cwd")
        or os.getcwd()
    )
    try:
        rel = os.path.relpath(os.path.abspath(path), os.path.abspath(root))
    except ValueError:
        return 0
    if rel.startswith(".."):
        return 0  # Outside the repo (scratchpad, plan file) — not our business.

    rel = rel.replace(os.sep, "/")

    # A git worktree under .claude/worktrees/<name>/ is a full checkout of the repo, so its
    # paths are repo paths one level down. CLAUDE_PROJECT_DIR points at the main checkout
    # even when the session works in a worktree, which made every web/*.tsx write there
    # read as `.claude/worktrees/<name>/web/...` and fail the `web/` prefix test. Strip the
    # worktree prefix so the rule judges the path the worktree itself would commit.
    if rel.startswith(".claude/worktrees/"):
        parts = rel.split("/", 3)
        if len(parts) == 4:
            rel = parts[3]

    for exts, allowed, message in RULES:
        if rel.endswith(exts) and not rel.startswith(allowed):
            print(
                f"Stack boundary violation (CLAUDE.md rule 7): {rel}\n"
                f"{message}\n"
                f"Allowed prefixes: {', '.join(allowed)}",
                file=sys.stderr,
            )
            return 2

    return 0


if __name__ == "__main__":
    sys.exit(main())
