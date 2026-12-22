# `supabase/` — Database, RLS, Auth, Storage and cron

**The Edge Functions are gone (Phase 6, 2026-11-26).** All 34 folders were deleted; **33** run
in Go under `web/internal/api/fn/`, at the same `/functions/v1/{name}` paths. The 34th,
`hotel-search`, was retired rather than ported (PR #48 moved web hotel search into the app). This directory keeps
Postgres, migrations, RLS, Auth, Storage and pg_cron. See `../docs/GO-MIGRATION.md`.

The Supabase project that hosts the application's database, auth, storage and real-time. The application's own backend logic lives in the Go service (`web/`); there is no separate Ktor service and no second backend. See `../docs/GO-MIGRATION.md`.

## Status

**Running locally.** `supabase init` has been run, both migrations apply cleanly, and
`seed.sql` provisions dev data on every reset. 34 tables, 18 enums.

```bash
supabase start          # boot the stack
supabase db reset       # replay migrations + seed from an empty database
supabase status         # URLs and keys
```

Seeded logins, all with password `DevPassword!234`:
`gyasi@example.com` (agent), `jordan.hayes@example.com` (client with a trip),
`sam.rivera@example.com` (archived client).

**RLS is enabled on all 34 tables and only three policies exist** — the self-read
policies on `account`, `platform_user` and `client` that Login needs. Everything else is
service-role-only until the full RLS pass lands. That is safe by default, but it also
means server-only columns are protected by GRANTs and service-role-only functions, not by
policies. Use the `rls-policy` skill for the rest; it
tests each policy under a forged JWT rather than just writing it.

## Initialize

```bash
# Install Supabase CLI (Mac/Linux)
brew install supabase/tap/supabase

# Initialize the local project
cd supabase
supabase init

# Link to a remote Supabase project (after creating one at supabase.com)
supabase link --project-ref <your-project-ref>

# Start local development environment
supabase start
```

After `supabase init` the layout will be:

```
supabase/
├── config.toml              # Supabase project config
├── migrations/              # SQL migrations, applied via `supabase db reset`
├── seed.sql                 # Optional seed data for local dev
└── tests/                   # Optional pgTAP database tests
```

## Migrations

Migrations live in `supabase/migrations/` and follow Supabase CLI conventions:

```
migrations/
├── 20260514120000_initial.sql
├── 20260520093000_add_trip_template.sql
└── ...
```

Workflow:

```bash
# Create a new migration
supabase migration new <descriptive_name>

# Apply local migrations
supabase db reset

# Production is NOT applied from here and NOT from GitHub Actions. Supabase's GitHub
# integration applies new migrations itself on merge to the `production` branch
# (Project Settings > Integrations > GitHub, "Deploy to production"). It no longer deploys
# any Edge Functions: there are none, and config.toml declares none.
# Nothing in .github/workflows/ runs `db push`.

# Generate TypeScript types from the local schema (for web/)
supabase gen types typescript --local > ../web/types/supabase.ts
```

**New functions, tables and sequences start closed** to `anon` and `authenticated` (migration
`20261222175234`). Grant what you mean to open, and add a function `authenticated` may run to the
list in `tests/public_schema_closed_by_default.sql`. A SQL suite that calls its own `pg_temp`
helpers as an API role needs this line right after `BEGIN;`, which rolls back with the suite:
`ALTER DEFAULT PRIVILEGES GRANT EXECUTE ON FUNCTIONS TO PUBLIC;`

## The API is in Go, not here

There are no Edge Functions in this repo any more. A new endpoint is a Go package under
`web/internal/api/fn/<name>/`, registered in `web/internal/api/registry.go` and
`ported.go`. Run it with `go run ./cmd/server` from `web/`.

**Still owed (Gyasi):** the four pg_cron jobs below still post to
`<project-ref>.supabase.co/functions/v1/<name>` with a service-role bearer. They have to be
re-pointed at the Go service and moved to `STA_CRON_SECRET` (ruling 13) when it is deployed;
until then the URLs in the sections below describe what is currently stored in the vault, not
what will be correct after the Render setup. A cron job that 401s fails SILENTLY — that is how
cruise-sync sat broken for weeks — so check the job's own result, not just that it ran.

## Production auth settings — set by hand, guarded by nothing

`config.toml` configures the **local** stack. Nothing runs `supabase config push`, and the
GitHub integration's production deploy covers migrations, Edge Functions and storage buckets
only — auth config is explicitly not included. So `.github/scripts/check_auth_config.py`
guards a file the hosted project never reads.

That is deliberate (pushing `config.toml` as it stands would set production's Site URL to
`http://localhost:3000`), but it means these must be set in the dashboard and re-checked by
hand. **Three of the five default WRONG on a new hosted project:**

| Setting | Hosted default | Must be | Breaks if wrong |
|---|---|---|---|
| Minimum password length | 6 | **12** | `web/lib/validation/auth.ts` and `AuthValidation.kt` both promise 12; the server would accept what the UI rejects |
| Required characters | none | **lower + upper + digits** | The 2.1.2 strength meter becomes a liar |
| Manual linking | off | **on** | Screen 2.1.8's `linkIdentity()` is refused outright |
| Confirm email | on | **on** | With it off, `handle_user_email_confirmed()` adopts a pre-created client record for anyone who knows the address |
| Secure email change | on | **on** | 2.1.3 promises both addresses are mailed |

Also set, once, or every deployed function answers browsers with a localhost CORS header
(`functions/_shared/cors.ts` caches it at module load):

```bash
supabase secrets set ALLOWED_ORIGIN=<the production origin> --project-ref <prod-ref>
```

## Cruise sync secrets (P2)

The cruise catalog sync (`functions/cruise-sync`, migrations `20260909001124` and
`20260909001125`) needs one secret to work and two more for the schedule to fire. All three
are set out of band, the same way `ALLOWED_ORIGIN` is — none of them
belongs in git.

**The API key.** track.cruises relays through RapidAPI; the free BASIC plan is 100
requests/month, and there is no direct subscription (see `../docs/Free-Travel-APIs.md` §4.8).

```bash
supabase secrets set TRACK_CRUISES_API_KEY=<the RapidAPI key> --project-ref <prod-ref>
```

Locally the same value goes in `supabase/.env.local` (gitignored by `.gitignore` here), and
reaches the runtime the same way as the hotel-search secrets — via `[edge_runtime.secrets]`
and `npm run supabase:start`. For an edit-and-reload loop on this function specifically:

```bash
supabase functions serve cruise-sync --env-file supabase/.env.local
```

Note the variable name: the raw RapidAPI header is `X-RapidAPI-Key`, which is **not** a valid
environment-variable name — no shell can export it and most dotenv parsers drop it. The
client adds the header itself.

**The schedule.** `public.cruise_sync_tick()` reads its two values from Vault, and returns
NULL with a notice when either is missing — so a fresh local stack schedules a job that
deliberately does nothing rather than spending a metered budget in the background. To arm it
on a real project:

> ⚠️ **`<service-role key>` below is a placeholder. Replace it, and use the LEGACY key.**
> Production ran for two weeks with the literal placeholder text in that secret. Every weekly
> tick 401'd at the gateway with `UNAUTHORIZED_INVALID_JWT_FORMAT`, `cron.job_run_details`
> recorded `succeeded` each time (it only measures whether the statement ran), and the public
> page showed "No sailings on the books for that yet" — correct copy for an empty catalog, and
> indistinguishable from this. `cruise_sync_tick()` now RAISES on a value that is present but
> not JWT-shaped, so a repeat turns the cron job red instead of silent. It must be the legacy
> service-role JWT (three dot-separated base64url segments); an `sb_secret_…` key is not a JWT
> and `cruise-sync` sets `verify_jwt = true`, so the gateway rejects it before the function runs.

```sql
select vault.create_secret(
  'https://<project-ref>.supabase.co/functions/v1/cruise-sync',
  'cruise_sync_function_url');
select vault.create_secret('<service-role key>', 'cruise_sync_service_role_key');
```

**Order matters, and the first step is not the secrets.** `cruise_sync_tick()`, `pg_cron`,
`pg_net` and `cruise_sync_scope` all arrive with migrations `20260909001124`/`…25`, which
Supabase's GitHub integration applies when **`production` moves** — not when `dev` does. So
until the release reaches `production`, the two statements above have nothing to call and
there is no cron job to arm. In order:

1. `dev` → `production`, and let the integration apply the migrations.
2. `supabase secrets set TRACK_CRUISES_API_KEY=…` (the function 500s without it, by design —
   it distinguishes "nobody configured this" from "the month is spent").
3. The two `vault.create_secret` calls above.
4. Verify, below. Do not wait a week to find out.

**Locally the URL is different, and this is the wrinkle worth knowing.** `pg_net` runs
*inside* the database container, where `127.0.0.1` is the database itself — not the API
gateway. The functions gateway is reachable on the Docker network as `kong:8000`:

```sql
-- LOCAL ONLY. Verified working; hosted projects use the https URL above.
select vault.create_secret(
  'http://kong:8000/functions/v1/cruise-sync', 'cruise_sync_function_url');
select vault.create_secret('<local service-role key from `supabase status`>',
  'cruise_sync_service_role_key');
```

**No other `http://` address works.** Every tick gets its secret from `cron_bearer_for()`, which
raises unless the address starts with `https://` or is exactly `http://kong:8000/...`. The cron run
then shows as failed and nothing is sent.

**Verifying the chain without waiting for Monday, and without spending quota.** Fire the
tick by hand exactly as `pg_cron` will. Disable every scope first and the run costs zero
provider requests while still exercising the whole path — tick → `pg_net` → gateway →
function → `cruise_sync_run`:

```sql
update cruise_sync_scope set enabled = false;          -- 0 provider requests
select public.cruise_sync_tick();                      -- returns a pg_net request id
-- ...then, a few seconds later:
select status_code, content from net._http_response order by id desc limit 1;
select trigger, status, scopes_run, requests_spent from cruise_sync_run
 order by started_at desc limit 1;
```

Expect `200`, and a `cruise_sync_run` row whose `trigger` is `cron` — that last detail is
what proves the tick's request body arrived rather than the handler defaulting. A `NULL`
from the tick means Vault is missing a secret; nothing was sent and nothing was spent.
Re-enable the scopes afterwards.

**Or just ask the watchdog.** `cruise_sync_watchdog()` (20260930110000) is the one call that
answers "did the weekly sync actually happen", and it is what runs on a schedule at 09:30
Monday, four minutes behind the last of the four ticks (09:17, 09:20, 09:23 and 09:26 —
several small runs rather than one, so each stays under the relay's per-minute limit; see
the cruise_sync_ahead_and_paced migration):

```sql
select public.cruise_sync_watchdog();
```

`ok` means a call was dispatched, the gateway accepted it, and the function opened a run.
`unprovisioned` means the Vault is empty, which is the expected answer on a laptop and is
deliberately not an error. Anything else RAISES, with the cause named: a 401 tells you the
key is JWT-shaped but not valid for this project, a 403 that `TRACK_CRUISES_API_KEY` is
unset, a 404 that the function is not deployed or lost its `[functions.cruise-sync]` block.
It reads only local tables, so it costs nothing against the 100-request month.

Why it exists: **the shape guard above cannot catch a key that is well-formed and wrong.**
For the weeks the catalog sat empty, `cron.job_run_details` was green (it measures whether
the statement ran), the 401 sat unread in `net._http_response` until pg_net pruned it, and
`cruise_sync_run` had zero rows — which is also exactly what a project that has never
synced looks like. Three layers, all reporting success. The watchdog raises instead, because
a red cron job is the only alerting channel this system has.

`cron.job_run_details` keeps 14 days. The daily job `cron-run-log-purge` (06:40 UTC) removes older
rows, so look at a failed run within two weeks.

To see it work, give the Vault a JWT-shaped key that is not this project's, run the tick,
wait a few seconds and call the watchdog. The tick will dispatch happily; the watchdog will
not.

**Do not leave the Vault secrets in a local stack.** With them present, this laptop's cron
spends 4–5 real requests every Monday it happens to be awake, out of 100 for the month.
That is precisely what the no-op-without-secrets behaviour exists to prevent, so removing
them restores it:

```sql
delete from vault.secrets
 where name in ('cruise_sync_function_url', 'cruise_sync_service_role_key');
```

**Optional.** `CRUISE_SYNC_MONTHLY_CEILING` (default 90) caps requests per calendar month,
holding back ~10 of the free tier's 100 for quote-time detail fetches. Raise it with the plan
— PRO is 10,000 — and nothing else in the code needs to change.

Sanity checks, all readable from SQL: `cruise_api_request` is the request ledger (one row per
HTTP attempt, month-to-date is the budget), `cruise_sync_run` is one row per invocation, and
`cruise_sync_scope` is what the sync is allowed to fetch. Widening the sync is an `UPDATE` on
that last table, not a deploy.

## Notification secrets (§3.10 Stage 3b)

Advisors' web notifications (`functions/push-device`, `functions/push-dispatch`, migration
`20261017120000`) need one key pair and one vault secret. None belongs in git.

**The Web Push (VAPID) keys.** Generate a pair once per environment and never reuse the local
one in production:

```bash
deno eval 'import w from "npm:web-push@3.6.7"; console.log(w.generateVAPIDKeys())'
supabase secrets set VAPID_PUBLIC_KEY=<public> VAPID_PRIVATE_KEY=<private> \
  VAPID_SUBJECT=mailto:<an inbox the push services can reach> --project-ref <prod-ref>
```

The PUBLIC key also goes to the web app as `NEXT_PUBLIC_VAPID_PUBLIC_KEY` (Vercel env, and
`web/.env.local` locally). It is public by design. The two must be the same pair: a browser
subscribed with one public key cannot receive pushes signed with another key's private half.
Changing the pair later silently orphans every existing subscription, so pick it once.

Without the keys `push-dispatch` answers 500 BEFORE claiming anything, so nothing is lost; rows
wait as `pending` until the keys exist.

**The tick.** `push_dispatch_tick()` runs every minute from pg_cron and posts to the function
only when something is due. It reuses `cruise_sync_service_role_key` (above) for its key, so the
one extra secret is the URL:

```sql
select vault.create_secret(
  'https://<project-ref>.supabase.co/functions/v1/push-dispatch',
  'push_dispatch_function_url');
-- LOCAL: 'http://kong:8000/functions/v1/push-dispatch', as for the cruise sync.
```

With either secret missing the tick returns `unprovisioned` and does nothing.

**Locally:** add the three `VAPID_*` lines to `supabase/.env.local` and restart with
`npm run supabase:start` (or `supabase functions serve --env-file supabase/.env.local`).
Firing the dispatcher by hand:

```bash
curl -X POST http://127.0.0.1:54321/functions/v1/push-dispatch \
  -H "Authorization: Bearer $(supabase status -o json | jq -r .SERVICE_ROLE_KEY)"
```

Answers `{"sent","retried","dismissed","gone"}`. Any user token is 403.

**Android: the Firebase service-account key.** Firebase console → Project settings → Service
accounts → Generate new private key. The whole JSON file, as ONE line:

```bash
supabase secrets set FCM_SERVICE_ACCOUNT_JSON="$(jq -c . < service-account.json)" --project-ref <prod-ref>
```

Locally it goes in `supabase/.env.local` the same way, single-quoted:
`FCM_SERVICE_ACCOUNT_JSON='{"type":"service_account",…}'`. A pasted multi-line file does not
parse. Delete the downloaded file afterwards; it can send to our app and nothing else.

With only one of VAPID or FCM set, that platform's devices answer "error". For an advisor
whose devices are ALL on that platform, the row retries and ends `failed`, visible in
`push_outbox`. For an advisor with devices on both, the other platform delivers and the row is
`sent`: the missing key then shows only in the function log ("push: … send failed"). Check both
keys after any change. The phone side
needs the four `firebase.*` values in `mobile/local.properties` (see its `.example`).
See `../docs/Push-Notifications-Security-Review.md`.

## Email secrets (§3.10 Stage 4)

Client email (`functions/email-dispatch`, `email-inbound`, `email-unsubscribe`, migration
`20261019120000`). Rulings: `../docs/Email-Provider-Review.md` §6; the library rules:
`../docs/SMTP-Library-Security-Review.md` §5. None of these belongs in git.

**Sending: the app-only IONOS mailbox, over SMTP on port 465.** Supabase blocks 25 and 587, and
`emailConfigFromEnv` refuses any other port for a real server.

```bash
supabase secrets set --project-ref <prod-ref> \
  EMAIL_SMTP_HOST=smtp.ionos.com EMAIL_SMTP_PORT=465 \
  EMAIL_SMTP_USER=<the app mailbox address> EMAIL_SMTP_PASSWORD=<its password> \
  EMAIL_FROM_ADDRESS=<the same address> \
  EMAIL_SITE_URL=https://storytailadventures.vercel.app \
  EMAIL_UNSUBSCRIBE_URL=https://<prod-ref>.supabase.co/functions/v1/email-unsubscribe
```

`EMAIL_SITE_URL` is production's web origin, the one `.github/workflows/deploy.yml` names: the
Vercel alias today, `https://adventures.story-tail.com` once the brand domain moves there (change it
then, or every email's links point at the old address).
IONOS sends only From an address on the mailbox's own domain, so `EMAIL_FROM_ADDRESS` is the
mailbox itself. Production uses `info@adventures.story-tail.com`, the mailbox Supabase Auth's SMTP
settings already use (Auth's settings are not readable by functions, so set the login here too;
change the password in both places). Without these `email-dispatch` answers 500 BEFORE claiming, so rows wait.

**The tick.** `email_dispatch_tick()` runs every minute and reuses `cruise_sync_service_role_key`:

```sql
select vault.create_secret(
  'https://<project-ref>.supabase.co/functions/v1/email-dispatch',
  'email_dispatch_function_url');
-- LOCAL: 'http://kong:8000/functions/v1/email-dispatch'.
```

**Receiving: the same `info@` mailbox, over IMAP** (`functions/email-inbox`, migration
`20261020120000`; Gyasi, 2026-10-16; `../docs/IMAP-Library-Security-Review.md`). Replies come
back to `info+<token>@adventures.story-tail.com`; every two minutes `email_inbox_tick()` posts to
`email-inbox`, which logs in with the SAME `EMAIL_SMTP_USER` / `EMAIL_SMTP_PASSWORD` on
`imap.ionos.com:993`, records each message and moves it to `Processed` or `Rejected`. Nothing new
to set beyond the tick's URL:

```sql
select vault.create_secret(
  'https://<project-ref>.supabase.co/functions/v1/email-inbox',
  'email_inbox_function_url');
```

`EMAIL_IMAP_HOST` / `EMAIL_IMAP_PORT` default to IONOS on 993; `EMAIL_IMAP_USER` /
`EMAIL_IMAP_PASSWORD` exist only for a local test server. No Resend, no MX record, no webhook.

**One more setting, read off the first real reply: `EMAIL_AUTHSERV_ID`.** Replies are trusted only
when the receiving server vouched for the sender, and only the verdict header IONOS itself writes
counts. Until this is set, every reply goes to `Rejected` (nothing is lost; the mail is still in the
mailbox for 30 days). After the first real reply arrives, open it in IONOS webmail (Rejected folder),
view its source, and copy the first word after the topmost `Authentication-Results:` (a host name,
such as `mx.ionos.com`; the exact value is unknown until then):

```bash
supabase secrets set --project-ref <prod-ref> EMAIL_AUTHSERV_ID=<that host name>
```

**Locally: Mailpit is the mail server.** The local stack runs one (web UI on :54324). Put this in
`supabase/.env.local` and restart with `npm run supabase:start`:

```bash
EMAIL_SMTP_HOST=inbucket
EMAIL_SMTP_PORT=1025
EMAIL_FROM_ADDRESS=gyasi.messages@adventures.story-tail.com
EMAIL_SITE_URL=http://localhost:3000
EMAIL_UNSUBSCRIBE_URL=http://127.0.0.1:54321/functions/v1/email-unsubscribe
```

`inbucket` is Mailpit's name on the stack's Docker network (its container name does not
resolve from the edge runtime). No user or password locally: plain SMTP is allowed only to the catcher, and only with no
credentials. Fire the dispatcher by hand as for push (`.../functions/v1/email-dispatch` with the
service-role key); a waiting row is due five minutes after the reply.

## Critical PCI rules for this directory

1. **No cardholder data, anywhere (since 2026-10-16).** No card tables, tokens, Stripe or card SDK. Free-text payment fields (`payment_milestone.pay_url`, `paid_reference`, `paid_note`) refuse card numbers by CHECK and in `_shared/payLink.ts`. See `../docs/Data-Model.md` §9.5 and §18.
2. **Every mutating Edge Function calls `_shared/audit.ts`** to write an `audit_event` row. See `../docs/Data-Model.md` §20.3.
3. **MFA step-up is enforced via `_shared/auth.ts`** for Inteletravel CSV imports that touch already-received commissions. See `../docs/Data-Model.md` §18.4.
4. **Pay links are advisor-only and audited.** `https://` only; written through `agent_set_milestone_pay_url` (service role), which writes an `audit_event` for every add, change and removal. Clients read `pay_url` and `paid_reference`, never `paid_note`.

## First migration

The initial migration should be generated from `../docs/Data-Model.md`. Claude can transcribe the inline DDL into `migrations/20260514120000_initial.sql`. See `../docs/Tech-Recommendations.md` §5.3 Step 5.

## Lead form secret (P2, §3.8)

The public "Message Gyasi" form posts through a Next.js server action, so `lead-message` sees
the web server's address, not the visitor's. The web sends the visitor's address beside a
shared key, and the per-address limit (five sends an hour) counts visitors only when the key
matches:

```bash
supabase secrets set LEAD_FORM_KEY=<a long random string>    --project-ref <prod-ref>
# and the same value on Vercel as STA_LEAD_FORM_KEY (server-only, never NEXT_PUBLIC_)
```

Unset on either side, the forwarded address is ignored and the limit counts the web server's
addresses instead: still a limit, just a coarser one. The Android app calls `lead-message`
directly, so its sends are counted by the phone's own address with no key.

## Hotel search secrets (P2)

`hotel-search` needs three values, and it fails closed without the first two — a missing
credential returns 403 rather than silently searching nothing.

```bash
supabase secrets set SERPAPI_API_KEY=<the SerpApi key>            --project-ref <prod-ref>
supabase secrets set HOTEL_SEARCH_CALLER_TOKEN=<a long random string> --project-ref <prod-ref>
supabase secrets set HOTEL_SEARCH_IP_PEPPER=<a long random string>    --project-ref <prod-ref>
```

**`HOTEL_SEARCH_CALLER_TOKEN` is half of a pair.** The same value goes into Vercel as
`STA_HOTEL_SEARCH_TOKEN` — deliberately *without* a `NEXT_PUBLIC_` prefix, because that
prefix is what would inline it into the browser bundle. It exists because the Supabase anon
key authenticates nobody: it is already public. Rotate both together or the hotels mode
goes quiet (and falls back to the curated catalog, which is the intended failure).

**`HOTEL_SEARCH_IP_PEPPER`** salts the rate limiter's visitor-IP hashes. Rotating it resets
every live counter, which is harmless. Losing it is also harmless — nothing is recovered
from those hashes by design, and a CHECK constraint refuses a bucket key that is not one.

Locally, put all three in `supabase/.env.local` (gitignored) and **start the stack through
the npm script**, which is what gets them into the runtime:

```bash
npm run supabase:start
```

`supabase start` on its own does *not* read `supabase/.env.local`. The `[edge_runtime.secrets]`
block in `config.toml` pulls each value from the environment via `env(NAME)`, and
`npm run supabase:start` is a plain `supabase start` with that file sourced first. Start the
stack the bare way and the runtime comes up with no secrets: `hotel-search` and `cruise-search`
then answer **403 "HOTEL_SEARCH_CALLER_TOKEN is not set"**, and Screen 2.0.4 shows its quiet
fallback in both modes — which looks exactly like a provider outage.

`supabase functions serve --env-file supabase/.env.local` also works and adds hot reload, but
it is a second long-running process; prefer it when you are editing a function, not as the way
to make search work at all.

### The budget is a table, not a constant

Ceilings, the cache TTL and the rate limits live in `hotel_search_config`, one row. The
defaults are the free tier's, held below the plan limits (200 of 250 a month, 40 of 50 an
hour) so the inquiry step that follows this one — which needs a property-details fetch of
its own — does not find the tank empty. Widening after a plan upgrade is an `UPDATE`:

```sql
UPDATE public.hotel_search_config
   SET monthly_ceiling = 800, hourly_ceiling = 160
 WHERE id;
```

Turning hotel search off is **`HOTEL_SEARCH_ENABLED=false` in Vercel** — one env var, no
deploy, and the page falls back to Gyasi's curated catalog.

Note what no longer works, because both were the documented answer until hotels moved into
Next.js: `hotel_search_config.enabled` and `STA_HOTEL_SEARCH_TOKEN` gate **cruise** search
only. The config table above is still read by nothing but the orphaned `hotel-search`
function, and the token is read by `cruise-search`. Unsetting either to stop hotel pricing
takes cruises down and leaves hotels running.

### Watching the spend

```sql
-- This month, and what the provider last told us. Ours over-counts (their cache is free
-- and we cannot see it), which is the safe direction.
SELECT count(*) FILTER (WHERE endpoint = 'search') AS spent_this_month,
       max(quota_remaining)                        AS provider_says_left
  FROM public.hotel_api_request
 WHERE created_at >= date_trunc('month', now());

-- Cache hit rate is the number that decides whether the free tier survives.
SELECT count(*) AS cached_searches FROM public.hotel_search_cache WHERE expires_at > now();
```

### Retention

`hotel_search_gc()` drops expired cache rows, old limiter buckets, and the destination and
dates from ledger rows older than `detail_retention_days` (30). The ledger row itself stays —
it is what the monthly count is derived from — so this never hands back searches already
spent.

Nothing schedules it. The local stack has no scheduler, so a migration creating a cron job
fails `supabase db reset`; on a deployed project, enable `pg_cron` and add:

```sql
SELECT cron.schedule('hotel-search-gc', '17 4 * * *', $$SELECT public.hotel_search_gc()$$);
```

**The privacy page states the 30 days as fact.** Leaving this unscheduled makes
`web/content/public/legal/privacy.ts` say something untrue about our own handling, which is a
different class of problem from a full table. Run it by hand if cron is not available:

```sql
SELECT * FROM public.hotel_search_gc();
```
