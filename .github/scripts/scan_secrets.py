#!/usr/bin/env python3
"""
Fail CI if a credential this stack uses is committed.

GitHub push protection covers many provider tokens, but only on push and only the shapes it
knows. This is the same check in the open, for the keys that would hurt here:

  - Supabase secret keys and personal access tokens
  - a JWT whose payload says role service_role (the old-style service key; it bypasses RLS).
    The anon key is a JWT too and is public by design, so the payload is read, not the shape.
  - Render API keys
  - private key blocks (APNs, FCM service accounts, TLS)
  - Stripe secret keys. Stripe is gone from the stack; one showing up is still a leak.

An SMTP password has no shape to look for. Keep those in Render's environment only.

Findings print the file, the line and the kind of key, never the value: CI logs are public.

Run: python3 .github/scripts/scan_secrets.py [--self-test]
"""
import base64
import json
import pathlib
import re
import subprocess
import sys

SERVICE_JWT = "service_role JWT"
PRIVATE_KEY = "private key block"

SHAPES = {
    "Supabase secret key": re.compile(r"(?<![A-Za-z0-9])sb_secret_[A-Za-z0-9_-]{16,}"),
    "Supabase access token": re.compile(r"(?<![A-Za-z0-9])sbp_[A-Za-z0-9_]{20,}"),
    "Render API key": re.compile(r"(?<![A-Za-z0-9])rnd_[A-Za-z0-9]{20,}"),
    "Stripe secret key": re.compile(r"(?<![A-Za-z0-9])[sr]k_(?:live|test)_[A-Za-z0-9]{8,}"),
    PRIVATE_KEY: re.compile(r"-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY(?: BLOCK)?-----"),
}
JWT = re.compile(r"eyJ[A-Za-z0-9_-]+\.(eyJ[A-Za-z0-9_-]+)\.[A-Za-z0-9_-]+")

# Made-up values in files that need one. Each entry names the file, the kind and how many are
# expected, so a real key added to the same file still fails. Do not list a folder here.
FIXTURES = {
    # The guard's own check that a JWT-shaped value passes. No project, no expiry.
    ("supabase/migrations/20260926180000_cruise_sync_tick_secret_guard.sql", SERVICE_JWT): 1,
    # A header around a key the test generates when it runs.
    ("web/internal/domain/fcm/fcm_test.go", PRIVATE_KEY): 1,
    # A service account whose key body is a dummy word.
    ("web/internal/api/fn/pushdispatch/pushdispatch_test.go", PRIVATE_KEY): 1,
}


def is_service_role(payload: str) -> bool:
    try:
        claims = json.loads(base64.urlsafe_b64decode(payload + "=" * (-len(payload) % 4)))
    except ValueError:
        return False
    return isinstance(claims, dict) and claims.get("role") == "service_role"


def scan(text: str) -> list[tuple[int, str]]:
    """(line number, kind) for every credential in the text."""
    hits = [(m.start(), kind) for kind, shape in SHAPES.items() for m in shape.finditer(text)]
    hits += [(m.start(), SERVICE_JWT) for m in JWT.finditer(text) if is_service_role(m.group(1))]
    return [(text.count("\n", 0, offset) + 1, kind) for offset, kind in sorted(hits)]


# Every key-shaped value below is built when the test runs, so this file holds none.
def fake_jwt(claims: dict) -> str:
    def part(value: dict) -> str:
        return base64.urlsafe_b64encode(json.dumps(value).encode()).decode().rstrip("=")

    return ".".join([part({"alg": "HS256", "typ": "JWT"}), part(claims), "c2lnbmF0dXJl"])


def self_test() -> int:
    body = "aB3" * 10
    caught = [
        ("sb_" + "secret_" + body, "a Supabase secret key"),
        ("sbp" + "_" + "0f" * 20, "a Supabase access token"),
        ("KEY=" + "rnd" + "_" + body, "a Render key"),
        ("sk" + "_live_" + body, "a Stripe key"),
        ("-----BEGIN " + "PRIVATE KEY-----", "a PKCS8 header"),
        ("-----BEGIN " + "EC PRIVATE KEY-----", "an EC header"),
        ("-----BEGIN " + "OPENSSH PRIVATE KEY-----", "an OpenSSH header"),
        ('"' + fake_jwt({"iss": "supabase", "role": "service_role"}) + '"', "a service_role JWT"),
        (fake_jwt({"role": "service_role", "x": "?>~"}), "a service_role JWT with url-safe characters"),
    ]
    ignored = [
        (fake_jwt({"iss": "supabase", "role": "anon"}), "the anon key, which is public"),
        ("sb_" + "publishable_" + body, "a publishable key"),
        ("an `sb_secret_...` key is not a JWT", "a key named in prose"),
        ("sb_" + "secret_abc123", "a short placeholder"),
        ("-----BEGIN " + "PUBLIC KEY-----", "a public key"),
        ("sbp_step_one background_job", "ordinary names"),
        ("eyJhbGciOiJ9.eyJub3QganNvbg.sig", "a JWT shape that does not decode"),
    ]
    failures = [f"MISSED {why}" for text, why in caught if len(scan(text)) != 1]
    failures += [f"FALSE+ {why}" for text, why in ignored if scan(text)]
    if failures:
        print("::error::scan_secrets self-test failed. The guard does not do what it claims.")
        for f in failures:
            print(f"  {f}")
        return 1
    print(f"scan_secrets self-test OK: {len(caught)} caught, {len(ignored)} ignored.")
    return 0


def main() -> int:
    if "--self-test" in sys.argv:
        return self_test()

    out = subprocess.run(
        ["git", "ls-files", "-z"], capture_output=True, text=True, check=True
    ).stdout
    paths = [p for p in out.split("\0") if p and pathlib.Path(p).is_file()]

    findings = []
    seen = dict.fromkeys(FIXTURES, 0)
    for path in paths:
        # Every shape is plain ASCII, so a stray byte in a file cannot hide one.
        text = pathlib.Path(path).read_bytes().decode("utf-8", errors="replace")
        for lineno, kind in scan(text):
            if (path, kind) in seen:
                seen[path, kind] += 1
                if seen[path, kind] <= FIXTURES[path, kind]:
                    continue
            findings.append(f"{path}:{lineno}: {kind}")

    # A fixture that has gone leaves a free pass behind, so the entry has to go with it.
    stale = [f"{path} ({kind})" for (path, kind), n in seen.items() if n < FIXTURES[path, kind]]

    if findings:
        print("::error::Credential committed.")
        for f in findings:
            print(f"  {f}")
        print("\nTreat it as leaked: revoke it where it was issued, then remove it. Server secrets")
        print("live in Render's environment. The value is not printed here on purpose.")
    if stale:
        print("::error::FIXTURES in scan_secrets.py lists values that are no longer there:")
        for s in stale:
            print(f"  {s}")
    if findings or stale:
        return 1

    print(f"Scanned {len(paths)} tracked files. No credentials.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
