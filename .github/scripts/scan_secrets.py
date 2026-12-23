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
  - a Postgres URL with a password in it
  - a Render deploy-hook URL with its key, which deploys the service for whoever holds it

What it cannot see: a secret with no shape of its own. There is no rule for SMTP passwords for
that reason, nor for the cron secret, the lead-form key or the Supabase JWT signing secret. A key
split over lines, joined from pieces or encoded again also passes. Keep server secrets in Render's
environment only.

Findings print the file, the line and the kind of key, never the value: CI logs are public.

Run: python3 .github/scripts/scan_secrets.py [--self-test]
"""
import base64
import hashlib
import json
import pathlib
import re
import subprocess
import sys

SERVICE_JWT = "service_role JWT"
PRIVATE_KEY = "private key block"
KEY_LABEL = r"(?:[A-Z0-9]+ )*PRIVATE KEY(?: BLOCK)?-----"

SHAPES = {
    "Supabase secret key": re.compile(r"(?<![A-Za-z0-9])sb_secret_[A-Za-z0-9_-]{16,}"),
    "Supabase access token": re.compile(r"(?<![A-Za-z0-9])sbp_[A-Za-z0-9_]{20,}"),
    "Render API key": re.compile(r"(?<![A-Za-z0-9])rnd_[A-Za-z0-9]{20,}"),
    "Stripe secret key": re.compile(r"(?<![A-Za-z0-9])[sr]k_(?:live|test)_[A-Za-z0-9]{8,}"),
    # With its body when the end marker is there, so FIXTURES allows one key and not any key.
    PRIVATE_KEY: re.compile(
        rf"-----BEGIN {KEY_LABEL}(?:(?:(?!-----BEGIN ).){{0,20000}}?-----END {KEY_LABEL})?", re.DOTALL
    ),
    # Not a hit: the local stack's published default, and a password that is only a placeholder
    # ($VAR, ${VAR}, <password>, [password], {password}, %s, ***).
    "Postgres URL with a password": re.compile(
        r"""postgres(?:ql)?://(?!postgres:postgres@(?:127\.0\.0\.1|localhost)(?![\w.-]))
            [^\s:/@"'`]*:
            (?!(?:\$\w+|\$\{[^}\s]*\}|<[^>\s]*>|\[[^\]\s]*\]|\{[^}\s]*\}|%[sqv]|\*+)@)
            [^\s@"'`]+@[\w.\[-]""",
        re.VERBOSE,
    ),
    "Render deploy hook": re.compile(
        r"api\.render\.com/deploy/[A-Za-z0-9-]+\?(?:[^\s\"'`]*&)?key=[A-Za-z0-9_-]{6,}"
    ),
}
JWT = re.compile(r"eyJ[A-Za-z0-9_-]+\.(eyJ[A-Za-z0-9_-]+)\.[A-Za-z0-9_-]+")

# Made-up values in files that need one: (file, kind) and the SHA-256 of each exact value, as
# scan() returns it. A different value in the same file still fails, whether it is added or
# swapped in. A private key with no end marker hashes as its header alone, so never list one.
FIXTURES = {
    # The guard's own check that a JWT-shaped value passes. No project, no expiry.
    ("supabase/migrations/20260926180000_cruise_sync_tick_secret_guard.sql", SERVICE_JWT): {
        "a0d7f8c20d12f7eb4cfb796526f6eea4a8ccc9d67747ea15ff34f047eb723227",
    },
    # A header around a key the test generates when it runs.
    ("web/internal/domain/fcm/fcm_test.go", PRIVATE_KEY): {
        "05e52e6d7785897b2ac837c924e5fefae0085b21b801907f9358b7cface9b445",
    },
    # A service account whose key body is a dummy word.
    ("web/internal/api/fn/pushdispatch/pushdispatch_test.go", PRIVATE_KEY): {
        "ca560afaf3ddad66c51fee101ce71adcf33725e91a439a3471365db0b2f40185",
    },
}


def is_service_role(payload: str) -> bool:
    try:
        claims = json.loads(base64.urlsafe_b64decode(payload + "=" * (-len(payload) % 4)))
    except ValueError:
        return False
    return isinstance(claims, dict) and claims.get("role") == "service_role"


def scan(text: str) -> list[tuple[int, str, str]]:
    """(line number, kind, value) for every credential in the text. Never print the value."""
    hits = [
        (m.start(), kind, m.group()) for kind, shape in SHAPES.items() for m in shape.finditer(text)
    ]
    hits += [
        (m.start(), SERVICE_JWT, m.group())
        for m in JWT.finditer(text)
        if is_service_role(m.group(1))
    ]
    return [(text.count("\n", 0, offset) + 1, kind, value) for offset, kind, value in sorted(hits)]


def sha256(value: str) -> str:
    return hashlib.sha256(value.encode()).hexdigest()


def check(files, fixtures) -> tuple[list[str], list[str]]:
    """What to report in these (path, text) pairs, and the fixtures that are no longer there."""
    findings, seen = [], set()
    for path, text in files:
        for lineno, kind, value in scan(text):
            digest = sha256(value)
            if digest in fixtures.get((path, kind), ()):
                seen.add((path, kind, digest))
            else:
                findings.append(f"{path}:{lineno}: {kind}")
    # A fixture that has gone leaves a free pass behind, so the entry has to go with it.
    stale = [
        f"{path} ({kind}, {digest[:12]})"
        for (path, kind), digests in fixtures.items()
        for digest in sorted(digests)
        if (path, kind, digest) not in seen
    ]
    return findings, stale


# Every key-shaped value below is built when the test runs, so this file holds none.
def fake_jwt(claims: dict) -> str:
    def part(value: dict) -> str:
        return base64.urlsafe_b64encode(json.dumps(value).encode()).decode().rstrip("=")

    return ".".join([part({"alg": "HS256", "typ": "JWT"}), part(claims), "c2lnbmF0dXJl"])


def fake_key(body: str) -> str:
    return f"-----BEGIN {'PRIVATE'} KEY-----\n{body}\n-----END {'PRIVATE'} KEY-----"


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
        (fake_key(body), "a private key with its body"),
        ("postgresql" + "://postgres:" + body + "@db.example.com:5432/postgres", "a Postgres URL"),
        ("postgres" + "://postgres.ref:p%40" + body + "@pool.example.com/x", "a pooled Postgres URL"),
        ("postgres" + "://postgres:" + "postgres@db.example.com/x", "the default password, not local"),
        ("https://api.render.com/deploy/" + "srv-" + body + "?key=" + body[:11], "a Render deploy hook"),
    ]
    ignored = [
        (fake_jwt({"iss": "supabase", "role": "anon"}), "the anon key, which is public"),
        ("sb_" + "publishable_" + body, "a publishable key"),
        ("an `sb_secret_...` key is not a JWT", "a key named in prose"),
        ("sb_" + "secret_abc123", "a short placeholder"),
        ("-----BEGIN " + "PUBLIC KEY-----", "a public key"),
        ("sbp_step_one background_job", "ordinary names"),
        ("eyJhbGciOiJ9.eyJub3QganNvbg.sig", "a JWT shape that does not decode"),
        ("postgresql" + "://postgres:" + "postgres@127.0.0.1:54322/postgres", "the local stack's URL"),
        ("postgresql" + "://db.example.com:5432/postgres", "a Postgres URL with no password"),
        ("postgres" + "://app:" + "${DB_PASSWORD}@db.example.com/x", "a password from a variable"),
        ("postgres" + "://app:" + "[YOUR-PASSWORD]@db.example.com/x", "a password placeholder"),
        ("https://api.render.com/deploy/" + "srv-" + body, "a deploy hook without its key"),
        ("https://api.render.com/v1/services/" + "srv-" + body + "/deploys", "the Render API"),
    ]
    failures = [f"MISSED {why}" for text, why in caught if len(scan(text)) != 1]
    failures += [f"FALSE+ {why}" for text, why in ignored if scan(text)]

    dummy, other = fake_key("AAA"), fake_key(body)
    allow = {("a_test.go", PRIVATE_KEY): {sha256(dummy)}}
    for why, text, want in [
        ("a listed value is allowed", dummy, (0, 0)),
        ("a value swapped for the listed one is reported", other, (1, 1)),
        ("a value added beside the listed one is reported", dummy + "\n" + other, (1, 0)),
        ("a listed value that has gone is reported", "", (0, 1)),
    ]:
        if tuple(map(len, check([("a_test.go", text)], allow))) != want:
            failures.append(f"FIXTURES: {why}, and that did not happen")
    if not check([("b_test.go", dummy)], allow)[0]:
        failures.append("FIXTURES: a listed value was allowed in another file")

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

    # Every shape is plain ASCII, so a stray byte in a file cannot hide one.
    findings, stale = check(
        ((path, pathlib.Path(path).read_bytes().decode("utf-8", errors="replace")) for path in paths),
        FIXTURES,
    )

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
