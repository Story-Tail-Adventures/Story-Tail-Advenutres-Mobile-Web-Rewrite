#!/usr/bin/env python3
"""
Fail CI if a security-reviewed Go library moved without its review moving too.

go-imap and htmlx are pinned to a version somebody read. The reviews say a bump happens only
after the diff is read, but a Dependabot PR that touches only web/go.mod and web/go.sum goes
green on its own. This compares the two sides:

  docs/IMAP-Go-Library-Security-Review.md   the "Pin exactly" rule: go-imap's version and its
                                            go.sum hash, plus go-message and go-sasl
  docs/HTMLX-Library-Security-Review.md     the "Pin by commit" rule: htmlx's version and both
                                            of its go.sum hashes

What it cannot see: a changed go.sum hash for go-message or go-sasl, or for go-imap's go.mod
file, because the IMAP review does not record those. `go mod verify` and the Go checksum database
stand behind them.

To take a bump: read the diff, update the pin in the review doc, and move go.mod in the same PR.

Run: python3 .github/scripts/check_pins.py [--self-test]
"""
from __future__ import annotations

import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
IMAP_DOC = "docs/IMAP-Go-Library-Security-Review.md"
HTMLX_DOC = "docs/HTMLX-Library-Security-Review.md"
GO_MOD = "web/go.mod"
GO_SUM = "web/go.sum"

IMAP = "github.com/emersion/go-imap/v2"
IMAP_MODULES = [IMAP, "github.com/emersion/go-message", "github.com/emersion/go-sasl"]
HTMLX = "github.com/mdigger/htmlx"


def rule(doc: str, title: str) -> str | None:
    """The text of the one bullet that starts with this bold title."""
    m = re.search(rf"^- \*\*{re.escape(title)}:\*\*(.*?)(?=^- |^#|\Z)", doc, re.M | re.S)
    return m.group(1) if m else None


def check(files: dict[str, str]) -> list[str]:
    problems: list[str] = []
    # doc, module, version, and the go.sum hashes the doc records by go.sum's own version text
    pins: list[tuple[str, str, str, dict[str, str]]] = []

    for doc, title, modules in (
        (IMAP_DOC, "Pin exactly", IMAP_MODULES),
        (HTMLX_DOC, "Pin by commit", [HTMLX]),
    ):
        text = rule(files[doc], title)
        if text is None:
            problems.append(f'{doc}: no "{title}" rule. This check reads the pin from it.')
            continue
        for module in modules:
            version = re.search(rf"`{re.escape(module)}\s+(v[^\s`]+)`", text)
            if not version:
                problems.append(f'{doc}: the "{title}" rule gives no version for {module}.')
                continue
            recorded = {}
            if module in (IMAP, HTMLX):
                m = re.search(r"`go\.sum`\s+records\s+`(h1:[^`]+)`", text)
                if m:
                    recorded[version[1]] = m[1]
                else:
                    problems.append(f"{doc}: no go.sum hash recorded for {module}.")
            if module == HTMLX:
                m = re.search(r"`(h1:[^`]+)`\s+for\s+its\s+`go\.mod`", text)
                if m:
                    recorded[version[1] + "/go.mod"] = m[1]
                else:
                    problems.append(f"{doc}: no go.sum hash recorded for {module}'s go.mod.")
            pins.append((doc, module, version[1], recorded))

    go_mod = re.sub(r"//[^\n]*", "", files[GO_MOD])
    for doc, module, version, recorded in pins:
        name = re.escape(module)
        required = re.findall(rf"^\s*(?:require\s+)?{name}\s+(v\S+)\s*$", go_mod, re.M)
        if required != [version]:
            problems.append(
                f"{module}: {doc} pins {version}, {GO_MOD} has {', '.join(required) or 'nothing'}."
            )
        if re.search(rf"^\s*(?:replace\s+)?{name}(?:\s+v\S+)?\s*=>", go_mod, re.M):
            problems.append(f"{module}: {GO_MOD} replaces it, so the reviewed code is not what runs.")

        sums = re.findall(rf"^{name} (v\S+) (h1:\S+)$", files[GO_SUM], re.M)
        if [v for v, _ in sums if not v.endswith("/go.mod")] != [version]:
            problems.append(f"{module}: {GO_SUM} does not hold {version} and only that version.")
        elif not set(recorded.items()) <= set(sums):
            problems.append(f"{module}: the {GO_SUM} hash is not the one {doc} records.")
    return problems


def self_test(files: dict[str, str]) -> int:
    """Break one thing at a time in memory. Each break must be reported."""
    imap = re.search(rf"{re.escape(IMAP)} (v\S+) (h1:\S+)", files[GO_SUM])
    htmlx = re.search(rf"{re.escape(HTMLX)} (v\S+) (h1:\S+)", files[GO_SUM])
    htmlx_mod = re.search(rf"{re.escape(HTMLX)} v\S+/go\.mod (h1:\S+)", files[GO_SUM])
    assert imap and htmlx and htmlx_mod
    other_hash = "h1:" + "A" * 43 + "="
    breaks = [
        ("go-imap bumped in go.mod", GO_MOD, f"{IMAP} {imap[1]}", f"{IMAP} v2.0.0-beta.99"),
        ("htmlx bumped in go.mod", GO_MOD, f"{HTMLX} {htmlx[1]}", f"{HTMLX} v1.0.9"),
        ("go-imap bumped in go.sum", GO_SUM, f"{IMAP} {imap[1]} ", f"{IMAP} v2.0.0-beta.99 "),
        ("go-imap hash changed", GO_SUM, imap[2], other_hash),
        ("htmlx hash changed at the same version", GO_SUM, htmlx[2], other_hash),
        ("htmlx go.mod hash changed at the same version", GO_SUM, htmlx_mod[1], other_hash),
        ("htmlx hash changed in its review", HTMLX_DOC, htmlx[2], other_hash),
        ("htmlx hash taken out of its review", HTMLX_DOC, "`go.sum` records", "`go.sum` holds"),
        ("go-imap replaced", GO_MOD, "\nrequire (", f"\nreplace {IMAP} => ../fork\n\nrequire ("),
        ("the IMAP rule removed", IMAP_DOC, "**Pin exactly:**", "**Pin:**"),
        ("the htmlx rule removed", HTMLX_DOC, "**Pin by commit:**", "**Pin:**"),
    ]
    failures = []
    for why, name, old, new in breaks:
        if old not in files[name]:
            failures.append(f"could not set up: {why}")
        elif not check({**files, name: files[name].replace(old, new, 1)}):
            failures.append(f"MISSED {why}")
    if failures:
        print("::error::check_pins self-test failed. The guard does not do what it claims.")
        for f in failures:
            print(f"  {f}")
        return 1
    print(f"check_pins self-test OK: {len(breaks)} breaks reported.")
    return 0


def main() -> int:
    files = {
        name: (ROOT / name).read_text(encoding="utf-8")
        for name in (IMAP_DOC, HTMLX_DOC, GO_MOD, GO_SUM)
    }
    problems = check(files)
    if problems:
        print("::error::A reviewed Go library and its security review disagree.")
        for p in problems:
            print(f"  {p}")
        print("\nRead the library's diff first, then update the review doc and go.mod together.")
        return 1
    if "--self-test" in sys.argv:
        return self_test(files)
    print("Go pins OK: go-imap, go-message, go-sasl and htmlx match their security reviews.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
