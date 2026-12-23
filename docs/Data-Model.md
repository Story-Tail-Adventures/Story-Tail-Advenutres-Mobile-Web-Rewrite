# Data Model
## Story-Tail Adventures — Web & Mobile CRM Platform

**Document Owner:** Gyasi Story — Owner / Travel Advisor
**Audience:** Internal — engineering, data, security
**Version:** 1.0 — Draft
**Date:** May 14, 2026
**Companion Documents:** BRD.md, Screen-Inventory.md

---

## 1. Executive Summary

This document defines the data structure that backs the Story-Tail Adventures platform across the web app, the mobile app, and the Ktor backend. It catalogues every domain entity the system needs, specifies the fields and relationships, and provides both Postgres physical-schema definitions and Kotlin data class shapes for the shared Kotlin Multiplatform module.

The model is designed around three north-star priorities established in the BRD:

**Operational replacement of Travefy** without losing any of the fidelity Travefy offers around client management, proposals, itineraries, supplier payment schedules, and trip history. Every Travefy concept has a home here.

**Strict PCI posture.** Cardholder data never sits raw in our database. We store Stripe-issued tokens, never the PAN, and every interaction with a stored card is audit-logged. Section 9 spells this out in detail.

> **Amended 2026-10-16 — the app holds no card at all.** The paragraph above is superseded.
> There is no Stripe, no token, no vault and no card reveal. The app never accepts, stores,
> logs or shows a card number, so it holds no cardholder data and sits outside PCI scope.
> Clients pay suppliers directly through a pay link on each payment milestone (§9.5). The
> four card tables in §9.1 to §9.4 are retired and dropped. See §18 for the new posture.

**Future-readiness for multi-agent and group-trip use cases.** Every entity that needs to know "which agent" or "which travel group" carries the right foreign keys today, even though MVP runs with a single agent.

The model spans roughly 40 entities organized into 12 domains. Most of them are needed in Phase 1 (MVP). Phase 2 adds search, leads, and API integration entities. Phase 3 adds multi-agent and group-trip entities. Every entity in this document is tagged with its phase so the implementation team can build incrementally without retrofitting.

---

## 2. Design Principles

These principles guide the choices in this model. Where the model deviates from a principle, the deviation is called out inline.

**UUIDs everywhere for primary keys.** Every entity uses a UUID v7 (time-ordered) as its primary key. This avoids the operational pain of integer sequences, makes records safe to expose in URLs and APIs, and is friendly to client-generated IDs for offline mobile work.

**Soft delete by default.** Most entities use `archived_at` rather than `DELETE`. Trip records, commission records, audit events, and financial documents are retained indefinitely for tax and compliance reasons. True deletion happens only for personal data on explicit client request (see Section 11).

**Timestamps on everything.** Every entity carries `created_at` and `updated_at`. Append-only entities (audit logs, message history, trip status history) carry only `created_at` because they don't mutate.

**Strong typing through enums.** Status values, document types, supplier categories, and similar lookups are modeled as Postgres enums (or check-constrained text) rather than free-text strings. Section 7 catalogues every enum.

**Sensitivity classification on every field.** Each field is labeled with one of: Public, Internal, PII, Sensitive PII, or Tokenized. The classification drives encryption-at-rest decisions, access logging requirements, and export/erasure handling.

**Optimistic concurrency on mutable entities.** Trips, Itineraries, Clients, and Proposals carry a `version` integer that increments on every save. This lets the mobile/web client and the backend detect conflicting edits — important when an agent and a client are both interacting with the same trip.

**One source of truth in the KMP shared module.** Domain types are defined once in the KMP shared module and compiled into the backend, the Android app, the iOS app, and the web app. The backend exposes JSON over HTTP that maps 1:1 to those shared types using `kotlinx.serialization`. Section 11 describes the layout.

**Schema migrations are versioned and forward-only.** We use Flyway-style numbered migration files; no down-migrations in production. Rolling forward is always preferred to rolling back.

**No premature multi-tenancy.** We model `agent_id` as a foreign key on entities the agent owns, but we do not partition the database by agency. If Story-Tail Adventures ever sells the platform to other agencies (Phase 4+), that's a database refactor with a forklift migration — and that's fine because we'll have learned a lot about what tenants actually need by then.

---

## 3. How To Read This Document

This document follows a consistent shape:

Section 4 is an **entity inventory** — a table listing every entity with its domain, phase, and one-line purpose. Use it as the map.

Sections 5 through 16 are **per-entity detail sections**, organized by domain. Each entity is presented with: purpose, phase marker, field list (with type, nullability, and sensitivity), relationships, indexes, constraints, notes, a Postgres DDL snippet, and a Kotlin data class snippet.

Sections 17 through 22 are **cross-cutting topics**: enums, PCI handling, multi-tenancy and sharing, audit/soft-delete patterns, KMP implementation notes, and migration strategy.

The final section is **Open Questions** — areas where the model is intentionally underspecified pending business or technical decisions.

### Sensitivity Markers

| Marker | Meaning | Treatment |
|---|---|---|
| **Public** | No protection beyond auth | Standard storage; standard logging |
| **Internal** | Internal business data, not customer-facing | Agent-scoped access; no special encryption |
| **PII** | Personally identifiable information | Encrypted at rest (column-level or table-space); access audit-logged |
| **Sensitive PII** | Government IDs, DOB, passport numbers | Encrypted at rest; MFA-gated access; full audit trail on every read |
| **Tokenized** | Never stored raw — only an opaque reference (Stripe token) | The raw value lives at Stripe; we hold only the token |

> **Amended 2026-10-16 — "Tokenized" no longer means Stripe.** No Stripe token exists in the
> schema any more (§9 is retired). The marker stays for the fields that still use it: link
> and invite token hashes and `integration.credentials_encrypted`. For those it means "only
> a hash or an encrypted copy is stored, never the raw secret."

### Phase Markers

| Marker | Meaning |
|---|---|
| **P1** | Phase 1 MVP — must exist at launch |
| **P2** | Phase 2 — self-guided search, leads, API integrations |
| **P3** | Phase 3 — multi-agent, group trips, deeper booking workflows |
| **P4** | Phase 4+ — future / aspirational |

---

## 4. Entity Inventory

| Entity | Domain | Phase | Purpose |
|---|---|---|---|
| Account | Identity | P1 | Authentication-level identity (one per login email) |
| User | Identity | P1 | Platform user record with role (Client / Agent / Admin) |
| Session | Identity | P1 | Active session tracking for security/audit |
| MfaDevice | Identity | P1 | Registered MFA method (TOTP, SMS, backup codes) |
| AuthEvent | Identity | P1 | Audit of login attempts and security events |
| AuthEventFlag | Identity | P1 | An advisor's "this sign-in looks off" mark on one AuthEvent (Screen 3.9.6) |
| Client | Client | P1 | Traveler profile (the end customer) |
| TravelPreference | Client | P1 | Preferences captured during onboarding |
| Companion | Client | P1 | Recurring travel companion linked to a client |
| TravelDocument | Client | P1 | Passport, visa, insurance certificate, etc. |
| Address | Client | P1 | Reusable address record (linked to client) |
| ClientNote | Client | P1 | Internal agent note on a client |
| ClientInvite | Client | P1 | Single-use code linking a pre-created Client to a new Account |
| Agent | Agent | P1 | Advisor profile |
| AgentInvitation | Agent | P3 | Pending agent activation (multi-agent) |
| AgentAvailability | Agent | P1 | Working hours and time zone |
| PipelineWeight | Agent | P1 | Per-stage probability the commission forecast multiplies by |
| AgentTimeOff | Agent | P1 | One out-of-office block (§3.12.2) |
| Supplier | Trip | P1 | Resort, cruise line, tour operator, etc. |
| Trip | Trip | P1 | Core unit of work — one trip end-to-end |
| TripComponent | Trip | P1 | Flight, hotel, cruise, transfer, excursion, etc. |
| Itinerary | Trip | P1 | Day-by-day presentation derived from the trip |
| ItineraryDay | Trip | P1 | One day within an itinerary |
| ItineraryActivity | Trip | P1 | One activity block within a day |
| Proposal | Trip | P1 | Snapshot of a trip presented to the client |
| TripTemplate | Trip | P1 | Reusable trip skeleton |
| Testimonial | Trip | P1 | A client's reflection on a completed trip, gated by approval |
| TripStatusHistory | Trip | P1 | Append-only record of every trip status transition |
| ~~PaymentCard~~ | Payment | Retired | **Retired 2026-10-16**, table dropped (§9.1). Was a Stripe-tokenized card |
| ~~CardAuthorization~~ | Payment | Retired | **Retired 2026-10-16**, table dropped (§9.2) |
| ~~AuthorizationRequest~~ | Payment | Retired | **Retired 2026-10-16**, table dropped (§9.3) |
| ~~CardUseEvent~~ | Payment | Retired | **Retired 2026-10-16**, table dropped (§9.4) |
| PaymentMilestone | Payment | P1 | Supplier payment schedule for a trip (deposit / interim / final), each with an optional pay link to the supplier |
| Commission | Commission | P1 | Expected/received commission per trip per supplier |
| CommissionImport | Commission | P1 | Batch record for an Inteletravel CSV import |
| CommissionImportRow | Commission | P1 | One line of an imported statement, its match, and the advisor's decision (added 20261012120000) |
| Lead | Lead | P2 | Quote request originating from public search |
| LeadSource | Lead | P2 | Origin of a lead (search inspiration tile, ad, referral) |
| Conversation | Communication | P1 | Threaded conversation between client and agent |
| Message | Communication | P1 | Individual message within a conversation |
| MessageAttachment | Communication | P1 | File attached to a message |
| MessageTemplate | Communication | P1 | Reusable email/message template |
| NotificationPreference | Communication | P1 | Per-user notification channel matrix |
| PushDevice | Communication | P1 | A signed-in device that has turned notifications on (§3.10 Stage 3b) |
| PushOutbox | Communication | P1 | One pending notification per thread, held through rest hours (§3.10 Stage 3b) |
| Document | Document | P1 | Generic file/asset (uploaded or generated) |
| SavedSearch | Search | P2 | Persisted search criteria for a client |
| Favorite | Search | P2 | Bookmarked search result |
| CruiseLine | Cruise Catalog | P2 | A cruise line, as synced provider content plus an editorial layer |
| CruiseShip | Cruise Catalog | P2 | A ship in a line's fleet, with its coverage window |
| CruisePort | Cruise Catalog | P2 | An embarkation port or port of call |
| CruiseSailing | Cruise Catalog | P2 | One dated departure — what a quote request points at |
| CruisePortCall | Cruise Catalog | P2 | One itinerary stop on a sailing, in order |
| CruiseSailingCabinPrice | Cruise Catalog | P2 | Per-cabin per-person fare for a sailing |
| CruiseSyncScope | Cruise Catalog | P2 | What the cruise sync may fetch — configuration, not code |
| CruiseSyncRun | Cruise Catalog | P2 | One invocation of the cruise sync and what it spent |
| CruiseSyncDispatch | Cruise Catalog | P2 | Correlation key between a scheduled tick and its pg_net reply |
| CruiseApiRequest | Cruise Catalog | P2 | Append-only ledger of every provider HTTP call (quota) |
| AuditEvent | System | P1 | Append-only log of significant actions |
| Integration | System | P2 | Configuration record for an external API (Amadeus, Hotelbeds, etc.) |
| FeatureFlag | System | P1 | Optional — toggles for partial rollouts |
| TripGroup | Group Trip | P3 | A group trip: public sign-up link, capacity, deadline, master trip. Designed 2026-10-14, next after P1 release |
| GroupLeader | Group Trip | P3 | A leader the agent assigned, before and after they claim an account |
| GroupOption | Group Trip | P3 | One thing a party can sign up for, with its price and deposit |
| GroupMember | Group Trip | P3 | One party in a group, its status, size, place in line, and its Trip |
| GroupTraveler | Group Trip | P3 | One person in a party, by the name on their ID |
| GroupMemberFlag | Group Trip | P3 | A leader's note to the agent about one party |

---

## 5. Identity Domain

### 5.1 Account

**Purpose:** The lowest level of identity. One account per login email. An account may belong to a Client or an Agent (one User of one type — the role determines which entry surfaces and screens are available).

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | UUID v7 primary key |
| `email` | `citext` | No | PII | Unique. Citext = case-insensitive |
| `email_verified_at` | `timestamptz` | Yes | Internal | Null until verified |
| `password_hash` | `text` | Yes | Tokenized | Null when social-only login |
| `auth_provider` | `text` | No | Internal | `email`, `google`, `apple`. `apple` is unused: Sign in with Apple was ruled out 2026-12-23 (BRD §6.1), and the value stays because Postgres cannot drop one from an enum without rebuilding the type |
| `auth_provider_id` | `text` | Yes | Internal | OAuth subject ID where applicable |
| `mfa_required` | `boolean` | No | Internal | `true` for all Agent accounts. Enforced by role, not by reading this column: agent Edge Functions (`requireAgentId`) and `current_agent_id()` require an `aal2` session (Tech-Recommendations §7) |
| `mfa_enrolled_at` | `timestamptz` | Yes | Internal | Null until MFA setup completes |
| `locked_at` | `timestamptz` | Yes | Internal | Non-null when account is locked. Written only by the `account-admin` Edge Function (Screen 3.9.5), together with a GoTrue ban; `requireUser` refuses a locked account. Row security refuses it too: `current_platform_user()` returns nothing while this is set, so a token issued before the lock reads no client data. Only the account's own `account` and `platform_user` rows stay readable |
| `locked_reason` | `text` | Yes | Internal | Free text from agent or system. Required on lock; never granted to the client |
| `last_login_at` | `timestamptz` | Yes | Internal | Set by the `auth.sessions` INSERT trigger (§5.5) |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |
| `archived_at` | `timestamptz` | Yes | Public | Soft delete |

**Relationships:**
- One Account → One User (1:1; the User record holds the role)
- One Account → Many Sessions
- One Account → Many MfaDevices
- One Account → Many AuthEvents

**Indexes:** unique on `(email)` where `archived_at is null`; index on `(last_login_at)` for activity reports.

#### 5.1.1 Relationship to Supabase Auth

`account.id` **is** `auth.users.id` — the same UUID, enforced by a foreign key with
`ON DELETE CASCADE`. Supabase Auth (GoTrue) creates the `auth.users` row; a
`SECURITY DEFINER` trigger, `public.handle_new_user()`, then creates the matching
`account`, `client`, and `platform_user` rows in one transaction.

Sharing the key matters for more than tidiness: it makes the JWT `sub` claim resolve
straight to `account.id`, so `_shared/auth.ts` does one hop to reach `platform_user`
instead of two, on every authenticated request.

**GoTrue owns credential state; `account` is the product-facing projection.** The schema
defines `account.password_hash`, `session`, `mfa_device`, and `auth_event`, all of which
shadow something GoTrue already maintains (`auth.users.encrypted_password`,
`auth.sessions`, `auth.mfa_factors`, `auth.audit_log_entries`). Do not double-implement:

| Concern | System of record | Our table's role |
|---|---|---|
| Password | `auth.users.encrypted_password` | `account.password_hash` stays **null**. Never write to it. |
| Name at sign-up | `auth.users.raw_user_meta_data` | `handle_new_user()` reads it in claim order — see below |
| Active sessions | `auth.sessions` | `session` backs the "Active Sessions" screen (device labels, revoke UI) |
| MFA factors | `auth.mfa_factors` | `mfa_device` backs the security-settings UI; the secret stays in GoTrue |
| Auth history | `auth.audit_log_entries` | `auth_event` is the user-visible security log |

**Where a new Client's name comes from.** `handle_new_user()` takes it from
`raw_user_meta_data` in order of how much the source actually knew:

1. `first_name` / `last_name` — our own forms (`registerAction`, the 2.0.6 gate) send
   exactly these two keys and nothing else
2. `given_name` / `family_name` — the OIDC standard claims, which is what a social sign-in
   provides; `signInWithOAuth` has no `options.data`, so it cannot send our keys
3. `name` / `full_name`, split on the first space
4. the placeholders `New` / `Traveler`

Branch 2 exists because without it every social sign-up created
`client.first_name = 'New'` — not just in the greeting but in the CRM row, on the trip, and
as the "agent's spelling" that adoption preserves. Branch 4 stays reachable regardless:
a provider can send no name claims at all.

**A CONFIRMED sign-up adopts an existing Client; sign-up itself never does.** The agent
routinely creates a Client record — and starts planning a trip against it — before the
traveler has an account (§6.1). Connecting the two is the "auto-match notice if the
platform detects existing records by email" in Screen Inventory 2.1.13.

*When* that connection is made is a security decision, and it is not at sign-up, so the
work is split across triggers:

| Trigger | Fires on | Does |
|---|---|---|
| `handle_new_user()` | `AFTER INSERT ON auth.users` | Creates `account`, a **fresh** `client`, and `platform_user` |
| `handle_user_email_confirmed()` | `AFTER UPDATE OF email_confirmed_at`, `NULL` → non-null | Clears any password set before the confirmation (2026-12-22). Repoints `platform_user.client_id` at the pre-created Client and disposes of the fresh one |
| `handle_user_email_changed()` | `AFTER UPDATE OF email`, another address | Clears the password, ends the sessions and removes every sign-in identity other than `email` (2026-12-22) |

An INSERT into `auth.users` happens the instant somebody types an address into a form.
Nobody has demonstrated they can read mail sent there. Adopting the pre-created record at
that moment would hand whoever knows a traveler's email address their name, phone, tags and
trips — and because `platform_user_client` is unique, it would also *consume* the record, so
the real traveler's later sign-up finds nothing to adopt and lands in a blank account while
the stranger keeps theirs. That is true even with confirmations on, where the stranger never
receives a session: the binding is already made and the rightful owner is locked out of
their own history. The `email_confirmed_at` transition is the first moment anything about
mailbox ownership has been shown, and only GoTrue performs it.

**This depends on `enable_confirmations` being on** (`supabase/config.toml`). With
confirmations off, GoTrue confirms the address itself milliseconds after the insert, and the
transition stops meaning anything. `.github/scripts/check_auth_config.py` fails the build if
that setting is ever flipped.

**A password never outlives a change in which mailbox the login has proven (2026-12-22).** The
link in the mail is what proves a mailbox, so only a password set after it counts:

| When | What happens | Where |
|---|---|---|
| The email is proven for the first time, by any route (sign-up link, sign-in link, reset link, invite, an advisor's manual verify, a social identity) | The password is cleared and any session ends, in the same transaction, for every login | `handle_user_email_confirmed()` |
| `auth.users.email` changes to another address (letter case aside) | The same, and every sign-in identity other than `email` (Google, say) is removed too. The link that finished the change opens a new session | `handle_user_email_changed()` |
| A login whose email is not proven yet is pointed at another Client | The same, right then. A proven login keeps its password | Trigger `platform_user_client_linked`, so the match above, a merge (§3.9.7) and an invite code (§6.7) are all covered |
| Once, when this shipped | Every `client` login that had a password had it cleared and its sessions ended. Advisor and admin logins were not touched, and no identity was removed | `clear_existing_client_passwords()` |

Opening the link still signs the traveler in, and they choose a password from there (Screen
2.1.5). `my_login_needs_password()` answers, for the caller's own login only, whether it signs in
by email and has no password (a login with no identity at all counts, since a mail link is its only
way in). A social sign-in has no password and loses nothing. An access token
issued before a clearing still reads until it expires (an hour at most), but cannot set a password,
because its session is gone. A login made by hand with a password and an unproven email loses that
password when the email is confirmed, advisors included. A login made by hand with a password and
"auto confirm" in the same step ends up with no password at all, because making it and confirming it
are one step: send that person a reset link before their first sign-in.

**A changed email leaves one way in: the new mailbox.** The rule covers more than the password. An
identity from another sign-in provider, such as Google, belongs to whoever linked it before the
change, so it goes too, and the person can link theirs again. MFA factors stay: a factor is a second step asked
for after signing in, never a way in by itself, and removing one would make the login weaker. The
one-time clean-up removes no identity, because plenty of travelers only ever use Google. It prints
three numbers instead: the logins it cleared, the client logins with an identity other than
`email`, and the client logins with an MFA factor.

**The functions above can only do this if they see every row in `auth`.** Row level security is on
for those tables, so the migration first checks that the role that owns the functions gets past it
(`role_sees_every_row()`), and applies nothing if it does not.

Two further rules keep the match itself safe. It requires `citext` email equality
(the whole address, letter case ignored), never a fuzzy name match, because attaching a
stranger's trips to an account is far worse than making someone type an invite code. And it requires the Client to be unclaimed — no
`platform_user` pointing at it — so a second sign-up on a shared address cannot take over a
Client already bound to somebody's account. Where two or more unclaimed rows match, nothing
is adopted: duplicates are a real state (Screen 3.9.7 exists to merge them) and guessing
between them would show one traveler another's trips. The invite-code path against
ClientInvite (§6.7) resolves that case, and the case where the traveler signs up with a
different address than the agent has on file, deliberately rather than by inference.

**An advisor's invite is the one exception, and it binds at invite time (§3.9, 2026-10-16).**
`generateLink(type: invite)` creates the auth user at once, so `account_admin_bind_invite()`
runs straight after it: it points the new sign-in at the client the advisor invited, deletes
the blank row `handle_new_user()` made, and sets `auth.users.raw_app_meta_data.invited_client_id`.
`handle_user_email_confirmed()` returns early for a user carrying that marker, so acceptance
cannot re-adopt by email onto a same-email record made in between (which would archive the real
one). This does not reopen the hole above: that hole is a stranger TYPING an address. Here the
advisor chose the record, the address is the one on it, and no session exists until the link
mailed to that address is opened. Mailbox proof still comes first; only the choice of record
moved earlier, made by a person rather than inferred. The invite is refused while another live
record shares the email.

**Which agent owns a self-registered client?** `client.agent_id` is `NOT NULL`, so the
trigger has to choose one. It reads `agent_id` from the signup's `raw_user_meta_data`
when present (the Screen Inventory 2.1.13 invite-code path), and otherwise falls back to
the sole active agent. With more than one active agent and no invite code the trigger
raises, rather than silently assigning a client to the wrong book of business — that is a
P3 multi-agent decision, and it should surface as an error rather than a data problem.

**Postgres DDL:**

```sql
CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE account (
    id              uuid PRIMARY KEY,
    email           citext NOT NULL,
    email_verified_at timestamptz,
    password_hash   text,
    auth_provider   text NOT NULL CHECK (auth_provider IN ('email','google','apple')), -- 'apple' is unused since 2026-12-23
    auth_provider_id text,
    mfa_required    boolean NOT NULL DEFAULT false,
    mfa_enrolled_at timestamptz,
    locked_at       timestamptz,
    locked_reason   text,
    last_login_at   timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    archived_at     timestamptz
);

CREATE UNIQUE INDEX account_email_active
    ON account (email) WHERE archived_at IS NULL;
CREATE INDEX account_last_login ON account (last_login_at);
```

**Kotlin (shared module):**

```kotlin
@Serializable
data class Account(
    val id: Uuid,
    val email: String,
    val emailVerifiedAt: Instant? = null,
    val authProvider: AuthProvider,
    val authProviderId: String? = null,
    val mfaRequired: Boolean,
    val mfaEnrolledAt: Instant? = null,
    val lockedAt: Instant? = null,
    val lockedReason: String? = null,
    val lastLoginAt: Instant? = null,
    val createdAt: Instant,
    val updatedAt: Instant,
    val archivedAt: Instant? = null
)
// passwordHash is intentionally not exposed in the shared model — backend-only.

// APPLE mirrors the Postgres enum and is never offered (ruled out 2026-12-23, BRD §6.1).
@Serializable
enum class AuthProvider { EMAIL, GOOGLE, APPLE }
```

### 5.2 User

**Purpose:** Platform-level identity carrying the role and linking to either a Client or Agent profile. Sits between Account (auth) and Client/Agent (domain).

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | UUID v7 |
| `account_id` | `uuid` | No | Public | FK → Account |
| `role` | `user_role` (enum) | No | Internal | `client`, `agent`, `admin` |
| `client_id` | `uuid` | Yes | Public | FK → Client when role = client |
| `agent_id` | `uuid` | Yes | Public | FK → Agent when role = agent |
| `display_name` | `text` | No | PII | Shown across the app |
| `avatar_url` | `text` | Yes | Public | Stored at S3/R2 |
| `time_zone` | `text` | No | Internal | IANA time zone (e.g., `America/Chicago`) |
| `locale` | `text` | No | Internal | BCP-47 (e.g., `en-US`) |
| `onboarding_step` | `text` | Yes | Internal | Which 2.1.x step the wizard is waiting on, e.g. `profile`. Null before it starts and after it finishes |
| `onboarding_completed_at` | `timestamptz` | Yes | Internal | Null until the client finishes (or skips through) the 2.1.9–2.1.14 wizard |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**Relationships:**
- One Account → One User (1:1)
- One User → 0..1 Client or 0..1 Agent (depending on role)

**Indexes:** unique on `(account_id)`; unique on `(client_id) where client_id is not null`; unique on `(agent_id) where agent_id is not null`.

**Constraints:** A check constraint enforces that exactly one of `client_id` or `agent_id` is set when `role` is `client` or `agent` respectively. Admin role may have neither.

**Postgres DDL:**

```sql
CREATE TYPE user_role AS ENUM ('client','agent','admin');

CREATE TABLE platform_user (
    id           uuid PRIMARY KEY,
    account_id   uuid NOT NULL REFERENCES account(id),
    role         user_role NOT NULL,
    client_id    uuid REFERENCES client(id),
    agent_id     uuid REFERENCES agent(id),
    display_name text NOT NULL,
    avatar_url   text,
    time_zone    text NOT NULL DEFAULT 'America/Chicago',
    locale       text NOT NULL DEFAULT 'en-US',
    onboarding_step         text,
    onboarding_completed_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CHECK (
        (role = 'client'  AND client_id IS NOT NULL AND agent_id IS NULL) OR
        (role = 'agent'   AND agent_id  IS NOT NULL AND client_id IS NULL) OR
        (role = 'admin')
    )
);

CREATE UNIQUE INDEX platform_user_account ON platform_user(account_id);
CREATE UNIQUE INDEX platform_user_client  ON platform_user(client_id) WHERE client_id IS NOT NULL;
CREATE UNIQUE INDEX platform_user_agent   ON platform_user(agent_id)  WHERE agent_id  IS NOT NULL;
```

Table name is `platform_user` to avoid colliding with the Postgres reserved word `user`.

`onboarding_step` is where the wizard resumes. Pattern G (Screen-Inventory §4.3) promises
"the ability to save progress and resume later", and `onboarding_completed_at` alone cannot
keep that promise — it says whether the wizard is done, not where it got to, so an
abandoned wizard restarts from the welcome screen. It holds the slug of the step waiting to
be filled in, is advanced as each step is saved, and is cleared when the wizard completes.

It is stored rather than derived from the data because the two disagree in exactly the case
that matters: somebody who deliberately skipped a step has no row to infer from, and a
derived cursor would send them back to a screen they already declined.

`onboarding_completed_at` is what routes a first sign-in to Screen 2.1.9 Welcome instead
of the dashboard. It lives here rather than on Client because it describes the *account
holder's* progress through a wizard, not a fact about the traveler: an agent-created
Client that nobody has signed into has no onboarding state to record. Skipping every
optional step still sets it — the wizard being "done" is not the same as the profile being
complete, and conflating the two would trap someone in the wizard forever.

**Kotlin:**

```kotlin
@Serializable
data class User(
    val id: Uuid,
    val accountId: Uuid,
    val role: UserRole,
    val clientId: Uuid? = null,
    val agentId: Uuid? = null,
    val displayName: String,
    val avatarUrl: String? = null,
    val timeZone: String,
    val locale: String,
    val onboardingStep: String? = null,
    val onboardingCompletedAt: Instant? = null,
    val createdAt: Instant,
    val updatedAt: Instant
)

@Serializable
enum class UserRole { CLIENT, AGENT, ADMIN }
```

### 5.3 Session

**Purpose:** Active authenticated sessions. Each device/browser gets a session; the agent's Security Settings shows them. Used for "sign out all devices" and suspicious-activity reviews.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `account_id` | `uuid` | No | Public | FK → Account |
| `device_label` | `text` | No | Internal | Parsed from user agent (e.g., "iPhone 15") |
| `ip_address` | `inet` | No | PII | — |
| `ip_country` | `char(2)` | Yes | Internal | Geo-resolved at start |
| `user_agent` | `text` | No | Internal | Raw UA |
| `started_at` | `timestamptz` | No | Public | — |
| `last_active_at` | `timestamptz` | No | Public | — |
| `revoked_at` | `timestamptz` | Yes | Public | Set on explicit sign-out |
| `expires_at` | `timestamptz` | No | Public | Hard expiration |

**Indexes:** index on `(account_id, last_active_at desc)`.

**Notes:** Session tokens are not stored here — they're JWT or opaque tokens validated server-side. This table is the audit/management surface.

### 5.4 MfaDevice

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `account_id` | `uuid` | No | Public | FK → Account |
| `kind` | `mfa_kind` enum | No | Internal | `totp`, `sms`, `backup_codes` |
| `label` | `text` | No | Internal | User-friendly ("Authy on iPhone") |
| `secret_encrypted` | `bytea` | Yes | Sensitive PII | TOTP secret, encrypted column-level. For SMS this stores the verified phone number encrypted. |
| `is_primary` | `boolean` | No | Internal | One primary per account |
| `enrolled_at` | `timestamptz` | No | Internal | — |
| `last_used_at` | `timestamptz` | Yes | Internal | — |
| `revoked_at` | `timestamptz` | Yes | Internal | — |

**Indexes:** index on `(account_id)`; partial unique index on `(account_id, is_primary) where is_primary and revoked_at is null`.

### 5.5 AuthEvent

**Purpose:** Append-only log of authentication-related events: login attempt, login success/failure, password reset request, MFA challenge, account lockout. Powers the Client Login Activity screen (3.9.6) and feeds fraud detection.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `account_id` | `uuid` | Yes | Public | Null on failed login when email is unknown |
| `email_attempted` | `citext` | Yes | PII | Captured for failed-login forensics |
| `event_type` | `auth_event_type` enum | No | Internal | See Section 17 |
| `result` | `text` | No | Internal | `success`, `failure`, `pending` |
| `ip_address` | `inet` | Yes | PII | Null when GoTrue recorded none for the session |
| `user_agent` | `text` | Yes | Internal | Null when GoTrue recorded none |
| `failure_reason` | `text` | Yes | Internal | When result = failure |
| `created_at` | `timestamptz` | No | Public | — |

**Indexes:** index on `(account_id, created_at desc)`; index on `(ip_address, created_at)` for rate limiting/fraud.

**Append-only:** no UPDATE, no DELETE except by retention policy (Section 21).

**Writer (2026-10-16, §3.9).** Nothing wrote this table before §3.9. Now a `SECURITY DEFINER`
trigger, `record_auth_session_start()`, runs `AFTER INSERT ON auth.sessions`: GoTrue opens one
session per sign-in, whatever the method, so it writes one `login_success` row (`result =
'success'`) with that session's `ip` and `user_agent`, and sets `account.last_login_at`. A token
refresh updates the session rather than inserting one, so it records nothing. Failed attempts
open no session and are **not recorded in P1** (they would need GoTrue's audit log or an auth
hook). `ip_address` and `user_agent` were made nullable because `auth.sessions` allows both to
be null, and an honest null beats an invented `0.0.0.0`. Locks, unlocks and sign-outs an advisor
performs are recorded in `audit_event`, not here: this table is what the CLIENT did. Only
service_role reads it; the advisor reads through `agent_client_login_activity()`.

### 5.6 AuthEventFlag

**Purpose:** An advisor's mark that one sign-in looks suspicious (Screen 3.9.6). Kept out of
AuthEvent because that table is append-only and a flag can be cleared. A flag never locks
anything by itself.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `auth_event_id` | `uuid` | No | Public | PK, FK → AuthEvent. One flag per sign-in |
| `flagged_by_agent_id` | `uuid` | No | Internal | FK → Agent |
| `created_at` | `timestamptz` | No | Public | — |

Clearing a flag deletes the row; both directions write an `audit_event`. Service-role only.

```sql
CREATE TABLE auth_event_flag (
    auth_event_id        uuid PRIMARY KEY REFERENCES auth_event(id),
    flagged_by_agent_id  uuid NOT NULL REFERENCES agent(id),
    created_at           timestamptz NOT NULL DEFAULT now()
);
```

---

## 6. Client Domain

### 6.1 Client

**Purpose:** The end traveler — Story-Tail Adventures' customer. One Client per real-world person. A Client record can exist before an Account is created (the agent often sets up a record in advance and then sends an invitation); when the client registers, their Account is linked via `User.client_id`.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `agent_id` | `uuid` | No | Public | FK → Agent (primary owner) |
| `first_name` | `text` | No | PII | — |
| `last_name` | `text` | No | PII | — |
| `preferred_name` | `text` | Yes | PII | — |
| `email` | `citext` | Yes | PII | Used for invite/link to Account |
| `phone` | `text` | Yes | PII | E.164 format |
| `date_of_birth` | `date` | Yes | Sensitive PII | For passport, supplier verification |
| `mailing_address_id` | `uuid` | Yes | Public | FK → Address |
| `important_dates` | `jsonb` | Yes | PII | Array of `{label, date, recurring}` for birthday, anniversary, etc. |
| `emergency_contact` | `jsonb` | Yes | PII | `{name, phone, relationship}`. Captured at Screen 2.1.10, edited at 2.5.2, surfaced on the itinerary and at 2.7.3 |
| `tags` | `text[]` | No | Internal | Free-form agent tags. **Not granted to the client role** |
| `status` | `client_status` enum | No | Internal | `active`, `archived`, `merged_into`. Agent-side lifecycle. **Not granted to the client role** |
| `merged_into_client_id` | `uuid` | Yes | Internal | When status = merged_into. **Not granted to the client role** |
| `notes` | `text` | Yes | Internal | Free-form agent notes (also see client_note table for structured history). **Not granted to the client role** |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |
| `archived_at` | `timestamptz` | Yes | Public | — |
| `version` | `integer` | No | Client-visible | Optimistic concurrency |

> **`lifetime_value_cents` was dropped on 2026-10-21 (§3.11 ruling).** This table once listed
> it as "Computed; cached for sort/filter". Nothing ever computed it: no trigger, function or
> Edge Function wrote it, and only the seed set a value, which was stale. Every reader
> (`agent_client_roster()`, Client Detail, and §3.11.5's report) derives lifetime value from
> the client's committed trips instead. A column that looks like the answer and is always
> wrong was a trap for exactly the reports work, so it went (migration
> `20261028120000_agent_reports`). The derived figure keeps the name `lifetime_value_cents` in
> those functions' results.
>
> **How a record becomes `merged_into` (§3.9 PR 2, October 2026).** Only through
> `account_admin_merge_clients()` (migration `20261024120000_client_merge`), called by the
> `account-admin` Edge Function's `merge` op. The retired row is kept, never deleted, with
> `merged_into_client_id` set to the kept record; records merged into it earlier are re-pointed,
> so a chain is always one hop. Everything that references `client` moves to the kept record:
> `trip` (and with it `commission`), `conversation`, `client_note`, `companion` (`client_id` and
> `linked_client_id`), `document`, `travel_document`, `testimonial` and `client_invite`. The
> migration fails if a new table references `client` and the merge does not move it.
> `travel_preference` (one row per client) takes the picker's values on the kept row; the
> retired row's stays where it is. `platform_user.client_id` moves only when the kept record has
> no sign-in; otherwise the retired sign-in is locked. The audit row (`client.merged`) holds both
> rows' every value from before and the id of every row that moved; there is no undo.
>
> **The client is the data subject, and reads their own row — September 2026.** Sensitivity
> here describes how a field must be HANDLED, not who may see it: `date_of_birth` is Sensitive
> PII and the traveler still reads it back, because it is their own birthday and Screen 2.1.10
> prefills the form with it. What a client must not see is what the AGENT wrote about them and
> the CRM's own bookkeeping. Five fields are therefore excluded from the column grant to
> `authenticated` — `notes`, `tags`, `lifetime_value_cents`, `status` and
> `merged_into_client_id`. The other fifteen are granted. (`lifetime_value_cents` was dropped
> on 2026-10-21; see the note below.)
>
> `client_self_select` alone did not achieve this. **RLS decides which ROWS; only a GRANT
> decides which COLUMNS**, and Supabase grants `SELECT` on the whole table to `authenticated`
> by default — so from the day that policy shipped, every traveler could read the agent's
> private notes on them. The `client_column_grant` migration revokes the table privilege and
> re-grants the fifteen. Note the trap: `REVOKE SELECT (col)` is a no-op against a table-level
> grant, so the table grant has to go first.
>
> A consequence worth knowing: `SELECT *` on `client` now fails outright for a client session
> rather than returning fewer columns. Every read must name its columns.

**Relationships:**
- Belongs to one Agent (primary owner). Phase 3 may add a `co_agent_id` for shared ownership.
- May have one linked Account via `User.client_id`. A Client without an Account is "agent-created and not yet activated."
- Has many Trips, Companions, TravelDocuments, Conversations, Documents, ClientNotes. (PaymentCards were dropped 2026-10-16, §9.1.)

**Indexes:** index on `(agent_id, status, last_name)`; index on `(email)`; full-text index on `(first_name || ' ' || last_name)` for search.

**Postgres DDL:**

```sql
CREATE TYPE client_status AS ENUM ('active','archived','merged_into');

CREATE TABLE client (
    id                      uuid PRIMARY KEY,
    agent_id                uuid NOT NULL REFERENCES agent(id),
    first_name              text NOT NULL,
    last_name               text NOT NULL,
    preferred_name          text,
    email                   citext,
    phone                   text,
    date_of_birth           date,
    mailing_address_id      uuid REFERENCES address(id),
    important_dates         jsonb DEFAULT '[]'::jsonb,
    emergency_contact       jsonb,
    tags                    text[] NOT NULL DEFAULT '{}',
    status                  client_status NOT NULL DEFAULT 'active',
    merged_into_client_id   uuid REFERENCES client(id),
    notes                   text,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),
    archived_at             timestamptz,
    version                 integer NOT NULL DEFAULT 1
);

CREATE INDEX client_agent_status ON client (agent_id, status, last_name);
CREATE INDEX client_email        ON client (email) WHERE email IS NOT NULL;
CREATE INDEX client_name_trgm    ON client USING gin ((first_name || ' ' || last_name) gin_trgm_ops);
```

**Kotlin:**

```kotlin
@Serializable
data class Client(
    val id: Uuid,
    val agentId: Uuid,
    val firstName: String,
    val lastName: String,
    val preferredName: String? = null,
    val email: String? = null,
    val phone: String? = null,
    val dateOfBirth: LocalDate? = null,
    val mailingAddressId: Uuid? = null,
    val importantDates: List<ImportantDate> = emptyList(),
    val emergencyContact: EmergencyContact? = null,
    val lifetimeValueCents: Long = 0,
    val tags: List<String> = emptyList(),
    val status: ClientStatus = ClientStatus.ACTIVE,
    val mergedIntoClientId: Uuid? = null,
    val notes: String? = null,
    val createdAt: Instant,
    val updatedAt: Instant,
    val archivedAt: Instant? = null,
    val version: Int = 1
)

@Serializable
data class ImportantDate(
    val label: String,          // "Birthday", "Anniversary", "Passport Expiry"
    val date: LocalDate,
    val recurring: Boolean = false
)

@Serializable
data class EmergencyContact(
    val name: String,
    val phone: String,          // E.164
    val relationship: String? = null
)

@Serializable
enum class ClientStatus { ACTIVE, ARCHIVED, MERGED_INTO }
```

### 6.2 TravelPreference

**Purpose:** Capture the client's travel style for personalization and agent reference.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `client_id` | `uuid` | No | Public | FK → Client (1:1 in practice) |
| `preferred_destinations` | `text[]` | No | PII | — |
| `travel_styles` | `text[]` | No | PII | Closed vocabulary, CHECK-enforced: `resort`, `cruise`, `adventure`, `family`, `romantic`, `group` |
| `dietary_restrictions` | `text[]` | No | Sensitive PII | Closed vocabulary, CHECK-enforced: `none`, `vegetarian`, `pescatarian`, `gluten_free`, `halal`. Allergies fall under health-adjacent PII |
| `dietary_notes` | `text` | Yes | Sensitive PII | Free text — the allergy or condition the chips cannot say |
| `accessibility_needs` | `text[]` | No | Sensitive PII | Closed vocabulary, CHECK-enforced: `none`, `mobility`, `quiet_room`, `service_animal`. Same reasoning |
| `accessibility_notes` | `text` | Yes | Sensitive PII | Free text — the arrangement the chips cannot say |
| `loyalty_programs` | `jsonb` | No | PII | Array of `{program, number, tier}` |
| `budget_band` | `text` | Yes | PII | CHECK-enforced: `budget`, `mid`, `premium`, `luxury` |
| `favorite_past_trips` | `text` | Yes | PII | Free text — what the client loved |
| `updated_at` | `timestamptz` | No | Public | — |

**Indexes:** unique on `(client_id)`.

**Why the three slug arrays are closed and the notes are separate.** Added September 2026
with Screen 2.1.11. `travel_styles`, `dietary_restrictions` and `accessibility_needs` are
what agent-side filtering (Screen Inventory §3.9.x) will eventually group on, so a
CHECK keeps them groupable — the alternative is every future consumer defending against
prose that arrived through a free-text box. But five chips cannot say "severe tree nut
allergy" or "CPAP, needs an outlet by the bed", and those sentences are the ones an advisor
relays to a resort. So they get their own columns rather than being appended into the
arrays, where they would be indistinguishable from a slug.

**Why `none` is stored rather than an empty array.** All three arrays are `NOT NULL DEFAULT
'{}'`, so an empty array already means "the row exists and this question was left blank".
An agent needs to tell that apart from "confirmed: nothing to worry about" — one of those
means call the resort and the other means do not. `none` is mutually exclusive with every
other member of its array, enforced in the Edge Function.

### 6.3 Companion

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `client_id` | `uuid` | No | Public | FK → Client (the owning client) |
| `first_name` | `text` | No | PII | — |
| `last_name` | `text` | No | PII | — |
| `relationship` | `text` | Yes | PII | "Spouse", "Child", "Friend" |
| `date_of_birth` | `date` | Yes | Sensitive PII | For passport, supplier verification |
| `passport_number_encrypted` | `bytea` | Yes | Sensitive PII | Column-encrypted |
| `passport_expiry` | `date` | Yes | Sensitive PII | — |
| `passport_country` | `char(2)` | Yes | PII | ISO 3166-1 alpha-2 |
| `frequent_flyer_numbers` | `jsonb` | No | PII | — |
| `is_invited_to_platform` | `boolean` | No | Internal | True if invited as their own client |
| `linked_client_id` | `uuid` | Yes | Public | If they have their own Client record |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |
| `archived_at` | `timestamptz` | Yes | Public | Soft delete, per §20.1 |

**Indexes:** index on `(client_id)`.

**Constraint:** at most 12 unarchived companions per client, enforced by a trigger. The cap
is a guard rail on a self-service form, not a business rule — a household larger than that
is added by the agent.

**Why `archived_at` arrived late.** §20.1 has always listed `companion` in the soft-delete
set and the initial migration did not give it the column, so Screen 2.1.12's "Remove" had
nothing to write and would have had to delete the row outright. Two reasons that is wrong
beyond the doc saying so: `travel_document.companion_id` references this table with no
`ON DELETE` clause, so a hard delete starts throwing a foreign-key violation the moment the
passport-scan flow links a document to a companion; and a traveler tidying their household
list has not asked for the trip records that mention those people to lose their subject.

### 6.4 TravelDocument

**Purpose:** Passport, visa, insurance certificate, or other documents the client uploads. Stored as references to `Document` for the actual file blob plus the structured metadata for expiration tracking.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `client_id` | `uuid` | No | Public | FK → Client |
| `companion_id` | `uuid` | Yes | Public | If document belongs to a companion |
| `document_id` | `uuid` | Yes | Public | FK → Document (the file blob). Null when the client has given the details but not yet uploaded a scan |
| `kind` | `travel_doc_kind` enum | No | Internal | `passport`, `visa`, `drivers_license`, `nexus`, `globalentry`, `insurance`, `vaccination`, `other` |
| `document_number_encrypted` | `bytea` | Yes | Sensitive PII | E.g., passport number |
| `issuing_country` | `char(2)` | Yes | PII | — |
| `issued_on` | `date` | Yes | PII | — |
| `expires_on` | `date` | Yes | PII | — |
| `notes` | `text` | Yes | PII | — |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |
| `archived_at` | `timestamptz` | Yes | Public | — |

**Indexes:** index on `(client_id)`, index on `(expires_on)` for expiration reminders.

**Why `document_id` is nullable.** Screen 2.1.10 asks for a passport number, expiry and
issuing country during onboarding, with no file upload — the scan comes later, from the
mobile camera flow. The structured metadata is the part that drives expiration reminders
and supplier verification, so it has to be storable on its own. A row with a null
`document_id` means "we know the passport details, we have no scan"; the reverse (a scan
with no parsed details) is also valid, which is why neither side is required.

### 6.5 Address

**Purpose:** Reusable address record. Clients have at most one mailing address today; the entity is separate so future use cases (multiple addresses, billing address) don't require a schema change.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `line1` | `text` | No | PII | — |
| `line2` | `text` | Yes | PII | — |
| `city` | `text` | No | PII | — |
| `region` | `text` | Yes | PII | State / province |
| `postal_code` | `text` | Yes | PII | — |
| `country` | `char(2)` | No | PII | ISO 3166-1 alpha-2 |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

### 6.6 ClientNote

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `client_id` | `uuid` | No | Public | FK → Client |
| `author_user_id` | `uuid` | No | Public | FK → User (the agent who wrote it) |
| `body` | `text` | No | Internal | Rich text / markdown |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |
| `archived_at` | `timestamptz` | Yes | Public | — |

**Notes:** Internal-only — never visible to the client.

### 6.7 ClientInvite

**Purpose:** A single-use code that binds a pre-created Client record to whichever Account
redeems it. Backs Screen 2.1.13 Connect with Agent / Invite Code.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `client_id` | `uuid` | No | Public | FK → Client — the record this code claims |
| `code_hash` | `text` | No | Tokenized | Hash of the single-use code. The plaintext exists only in the invitation email |
| `issued_by_user_id` | `uuid` | No | Public | FK → User (the agent who generated it) |
| `expires_at` | `timestamptz` | No | Internal | — |
| `accepted_at` | `timestamptz` | Yes | Internal | — |
| `accepted_account_id` | `uuid` | Yes | Public | FK → Account that redeemed it |
| `revoked_at` | `timestamptz` | Yes | Internal | Set when the agent cancels an outstanding invite |
| `created_at` | `timestamptz` | No | Public | — |

**Indexes:** unique on `(code_hash)`; index on `(client_id)`; partial index on
`(expires_at) where accepted_at is null and revoked_at is null` for expiry sweeps.

**Relationships:** Many ClientInvites may point at one Client over time (a reissued code),
but at most one may be unredeemed and unexpired at any moment.

**Notes:**

Distinct from AgentInvitation (§7.2), which provisions an *advisor* and is P3. This one
provisions nothing — the Client and its trips already exist; redeeming the code only
repoints `User.client_id` at that Client and discards the throwaway Client the sign-up
created.

Only the hash is stored, for the same reason a password is not stored in plaintext: a
leaked `client_invite` table would otherwise hand an attacker a working key to a named
traveler's itinerary, passport details and payment schedule. The code is short
enough to read over the phone (`STA-7HX2J9`), which makes it low-entropy, so redemption
must be rate limited per account and per IP, and a redemption attempt — successful or not
— writes an `audit_event`.

Redeeming is several writes, not one transaction, so it can stop partway. A
`client_invite.redeem_started` row is written before anything changes and
`client_invite.redeemed` last. A started row with no redeemed row for the same invite is an
unfinished redemption, and entering the same code again from the same account picks up where it
stopped. When something fails, a `client_invite.redeem_unfinished` row says where things were
left, if the database can still take it. Rows moved to the invited Client before a failure stay
there until that retry; moving everything in one SQL transaction is open.

Redemption is only ever performed by an Edge Function running as the service role. It
rewrites `platform_user.client_id`, which changes what an account can see (and clears the
password of a login whose email is not proven yet, §5.1.1), so it is a
mutation on the `client` blast radius and rule 3 applies in full.

---

## 7. Agent Domain

### 7.1 Agent

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `display_name` | `text` | No | Public | E.g., "Gyasi Story" |
| `pronouns` | `text` | Yes | Public | Optional — shown in client-facing communication where appropriate (referenced by Screen 3.1.7 Agent Profile Setup) |
| `email` | `citext` | No | PII | — |
| `phone` | `text` | Yes | PII | — |
| `avatar_url` | `text` | Yes | Public | §3.12.1: a PATH in the public `agent-avatars` bucket, `/storage/v1/object/public/agent-avatars/<agent id>/<v7>.<jpg\|png\|webp>`, never an absolute URL (inside a function's container the Supabase origin is `http://kong:8000` locally). Each surface puts it on its own public Supabase origin. Null means initials |
| `bio` | `text` | Yes | Public | Client-visible |
| `social_links` | `jsonb` | No | Public | `{instagram, facebook, linkedin, website}`, each a full `https://` URL or absent (§3.12.1). A CHECK allows no other keys and only `https://` strings |
| `email_signature` | `text` | Yes | Public | §3.12.4. Plain text, at most 8 lines and 500 characters, merge fields `{{agent.name}}` / `{{agent.phone}}` / `{{agent.email}}`. Null means the default. Printed on client message emails only, above the locked "Story-Tail Adventures · Hosted by Inteletravel" line, which is not stored |
| `time_zone` | `text` | No | Internal | IANA name. §3.12.2 offers North American zones only; drives working hours and rest hours |
| `status` | `agent_status` enum | No | Internal | `active`, `inactive`, `archived` |
| `commission_split_pct` | `numeric(5,2)` | Yes | Internal | If a sub-agent under a master |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**Indexes:** unique on `(email) where status != 'archived'`.

### 7.2 AgentInvitation

**Phase:** P3 (multi-agent)

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `email` | `citext` | No | PII | Invitee email |
| `invited_by_user_id` | `uuid` | No | Public | FK → User (an admin) |
| `token_hash` | `text` | No | Tokenized | Hash of single-use invitation token |
| `expires_at` | `timestamptz` | No | Internal | — |
| `accepted_at` | `timestamptz` | Yes | Internal | — |
| `accepted_agent_id` | `uuid` | Yes | Public | FK → Agent created on acceptance |
| `created_at` | `timestamptz` | No | Public | — |

### 7.3 AgentAvailability

**Phase:** P1. Edited on Screen 3.12.2 (ruled 2026-10-17). One row per agent, created with
the defaults on first read.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `agent_id` | `uuid` | No | Public | PK; FK → Agent |
| `weekly_schedule` | `jsonb` | No | Internal | Exactly seven keys `mon`…`sun`; each `null` (day off) or `{"start":"HH:MM","end":"HH:MM"}` on a 30-minute step, `start < end`, in `agent.time_zone`. Checked by `agent_weekly_schedule_valid()`. Default Mon to Sat 07:00 to 21:00, Sun off. **These are the advisor's working hours AND rest hours** (§3.12.2): push is quiet outside them |
| `response_time_hours` | `integer` | No | Public | "Usually replies within X hours", shown to clients. One of 2, 4, 12, 24, 48 (CHECK); default 24 |
| `time_off_blocks` | `jsonb` | No | Internal | **Retired 2026-10-17, never written or read.** Superseded by `agent_time_off` (§7.5). Dropped once nothing references it |
| `calendar_sync_provider` | `text` | Yes | Internal | `google` / `apple` / null. **Deferred** (§3.12.2): nothing writes it |
| `calendar_sync_refresh_token_encrypted` | `bytea` | Yes | Tokenized | OAuth refresh token, encrypted. Deferred with the above |
| `updated_at` | `timestamptz` | No | Public | — |

### 7.4 PipelineWeight

**Purpose:** The probability, per pipeline stage, that a trip in that stage will convert. The commission forecast multiplies expected commission by it. Read by Screen 3.2.1's "Commission expected" KPI and by 3.7.7 Commission Forecast / Pipeline View.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `agent_id` | `uuid` | No | Public | FK → Agent. Half of the primary key |
| `status` | `trip_status` enum | No | Public | The other half. **All six values carry a row** |
| `weight_pct` | `smallint` | No | Public | 0–100 |
| `updated_at` | `timestamptz` | No | Public | — |

**Why a table and not a `jsonb` column on Agent.** Four numbers would fit in a blob, and `agent_availability.time_off_blocks` is the cautionary example of what that costs: it is `jsonb` with no declared schema, so nothing can validate it and the calendar's availability layer is deferred because there is nothing to parse against. A keyed table gets a `CHECK (weight_pct BETWEEN 0 AND 100)` and an enum-typed `status` for free, and the forecast joins it in SQL rather than unnesting a blob per row.

**Every status carries a row, including the ones the forecast ignores.** `completed` is money already earned and `cancelled` is money that will not arrive, so neither belongs in a forward-looking figure — but leaving them out would make "which statuses count" an implicit rule living in whichever query happened to be written first. They are present with honest values and the forecast selects the open statuses explicitly.

**Defaults (set 2026-09-19, Gyasi's call — the moderate of three options offered):**

| `inquiry` | `proposal` | `booked` | `in_progress` | `completed` | `cancelled` |
|---|---|---|---|---|---|
| 20 | 50 | 100 | 100 | 100 | 0 |

These are defaults, not constants: the rows are seeded per agent and edited on 3.7.7 Commission Forecast (since 20261013120000, through `agent_set_pipeline_weights` in the `agent-commission` Edge Function: the four open stages only, refused as stale if they changed since the page loaded, and audited in the same transaction as `pipeline_weight.updated`). §3.12 Agent Settings does not (ruled 2026-10-17: its four tabs leave them on 3.7.7). They are also a guess — nobody has enough history in this platform to derive real conversion rates yet, which is the argument for making them editable rather than for picking better numbers now.

**The confidence figure** the prototype draws as "71%" is the weighted total over the unweighted one, not a stored value. It is therefore a property of the book's current shape, and it moves when trips move, which is the intended reading.

**Indexes:** primary key on `(agent_id, status)`. Nothing else — it is at most six rows per agent.

---

### 7.5 AgentTimeOff

**Phase:** P1 (§3.12.2, ruled 2026-10-17). One row per out-of-office block. A keyed table, not
the old `time_off_blocks` blob, so overlap is a constraint and not a hope.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | v7, minted by the caller |
| `agent_id` | `uuid` | No | Public | FK → Agent |
| `starts_on` | `date` | No | Internal | First day away, in `agent.time_zone` |
| `ends_on` | `date` | No | Internal | Last day away (inclusive). `ends_on >= starts_on` |
| `label` | `text` | Yes | Internal | "Family trip". At most 80 characters |
| `auto_reply_enabled` | `boolean` | No | Internal | Default false. Answers the first client message in each thread once per block (§12.12) |
| `auto_reply_text` | `text` | Yes | Internal | At most 600 characters; required when enabled. Merge field `{{return_date}}`. Refused if it holds a card number (§18.1a) |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**Constraints:** an exclusion constraint (`btree_gist`) forbids two blocks of one agent whose
`daterange(starts_on, ends_on, '[]')` overlap. "I'm back" sets `ends_on` to yesterday (or
deletes a block that has not started). Past blocks stay for history but the screen lists only
blocks with `ends_on >= today`. Agent-scoped RLS, writes through the `agent-settings` Edge
Function with an `audit_event` row each.

---

## 8. Trip Domain

This is the largest and most central domain. Trip is the unit of work the entire business orbits around.

### 8.1 Supplier

**Purpose:** A travel service provider — cruise line, resort, tour operator, airline. Lookup-style entity; rows are added as needed.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `name` | `text` | No | Public | "Royal Caribbean", "Sandals Resorts" |
| `kind` | `supplier_kind` enum | No | Public | `airline`, `hotel_brand`, `resort`, `cruise_line`, `tour_operator`, `insurance`, `transfer`, `other` |
| `payment_method_kind` | `supplier_payment_kind` enum | No | Internal | **Deferred, no producer (amended 2026-10-16).** Was: which Stripe pattern the agent UI uses. Stripe is gone, so nothing reads or writes it. Kept, not dropped; see the note below |
| `payment_api_endpoint` | `text` | Yes | Internal | **Deferred, no producer (amended 2026-10-16).** Was: the URL Stripe Vault and Forward posts to. There is no Vault and Forward. Kept, not dropped |
| `payment_portal_url` | `text` | Yes | Internal | The supplier's travel-advisor portal URL (e.g., Sandals' `taportal.sandals.com`). Informational only, for the advisor. Not a client pay link: that lives on `payment_milestone.pay_url` (§9.5) |
| `default_commission_pct` | `numeric(5,2)` | Yes | Internal | Default for new bookings; can be overridden per trip |
| `commission_payment_terms` | `commission_payment_terms` enum | Yes | Internal | `at_booking`, `after_travel`. **NULL means varies or unknown** (what the old `mixed` meant): no prefill, the advisor picks. Free text until 20261011120000 |
| `commission_payment_lag_days` | `integer` | Yes | Internal | Default days after booking / after travel, 0–365. NULL whenever the terms are NULL (CHECK) |
| `contact_email` | `text` | Yes | Internal | — |
| `contact_phone` | `text` | Yes | Internal | — |
| `notes` | `text` | Yes | Internal | — |
| `archived_at` | `timestamptz` | Yes | Public | — |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**The `supplier_payment_kind` enum**: `api` (supplier accepts payments via Stripe Vault and Forward), `portal` (supplier requires manual card entry into a web portal — triggers the PAN reveal workflow), `unknown` (not yet classified — default for new suppliers). See Section 17 for the full enum definition.

> **Amended 2026-10-16 — these payment fields lost their meaning.** The enum text above is
> superseded. There is no Stripe Vault and Forward and no card reveal, so `api` and `portal`
> trigger nothing. `payment_method_kind` and `payment_api_endpoint` are **deferred with no
> producer**: no screen sets them and no code reads them. They stay in the table rather than
> being dropped, because a P3 API booking flow may want a field like this, and that needs a
> new decision first. Every row reads `unknown` / NULL until then. `payment_portal_url`
> stays as a plain note for the advisor. How a client pays a supplier is now the pay link on
> each payment milestone (§9.5).

### 8.2 Trip

**Purpose:** The core entity. One Trip per actual travel experience for a client.

**Phase:** P1

**Note on `trip_type = 'group'` vs. Group Trip Coordination (Section 16):** A Trip with `trip_type = 'group'` is a single-trip designation (one client, the agent records this trip as a group event such as a family reunion) and is available from MVP. This is **not** the Group Trip Coordination feature in Section 16, which lets many parties sign up for one agent-built trip through a public page, each with their own Trip. That is Phase 3, designed 2026-10-14 and next after the P1 release; §16.7 lists the three changes it makes to this table (`group_id`, `is_group_master`, and a nullable `client_id` for the master trip).

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `client_id` | `uuid` | No | Public | FK → Client (primary traveler) |
| `agent_id` | `uuid` | No | Public | FK → Agent (denormalized from client for query speed) |
| `title` | `text` | No | PII | "Johnson Family Caribbean Escape" |
| `trip_type` | `trip_type` enum | No | Public | `cruise`, `all_inclusive`, `multi_destination`, `group`, `custom` |
| `status` | `trip_status` enum | No | Client-visible | `inquiry`, `proposal`, `booked`, `in_progress`, `completed`, `cancelled` |
| `status_changed_at` | `timestamptz` | No | Client-visible | — |
| `start_date` | `date` | Yes | PII | — |
| `end_date` | `date` | Yes | PII | — |
| `destinations` | `text[]` | No | Public | E.g., `['Bahamas', 'St. Maarten']` |
| `traveler_count` | `integer` | No | Public | — |
| `traveler_breakdown` | `jsonb` | Yes | PII | `{adults, children, infants}` |
| `total_value_cents` | `bigint` | No | Client-visible | Sum of components — what the trip costs them |
| `total_paid_cents` | `bigint` | No | Client-visible | **Computed** — `sum(payment_milestone.paid_cents)`, maintained by a trigger since `20260929100000`. See §9.5 |
| `total_commission_cents` | `bigint` | No | Internal | Sum of component commissions. **Never granted to the client role** |
| `currency` | `char(3)` | No | Public | ISO 4217 (`USD`, `EUR`, ...) |
| `template_id` | `uuid` | Yes | Public | FK → TripTemplate if created from one. **Given a producer 2026-09-28 by §3.4.13, and it doubles as that apply's IDEMPOTENCY KEY**: `agent_apply_template` refuses a trip that already carries one and answers `already_applied`, so a double-click, a retried request or a second tab all write nothing. A trip seeded from a pattern was seeded from ONE |
| `group_id` | `uuid` | Yes | Public | FK → TripGroup (P3). **Not in the database yet**: the initial migration left it commented out. Added with the rest of §16 |
| `cancellation_reason` | `text` | Yes | Client-visible | Free text on cancel |
| `refund_status` | `text` | Yes | Client-visible | **One of `none_expected`, `pending`, `partial`, `full`** since `20261001100000`, enforced by the `trip_refund_status_vocabulary` CHECK. NULL means **not stated**, which is a different fact from `none_expected`: one is an advisor who has not checked, the other is one who has. Written only by `agent_set_trip_status` on a `cancelled` call (§3.4.16), and only ever SET by one — a trip moved back out of `cancelled` keeps its refund history, because the money moved and reinstating the trip does not un-move it |
| `refund_detail` | `text` | Yes | Client-visible | The specifics behind `refund_status`, in the advisor's own words: *"Refunded $1,640 on Feb 12; $240 future-trip credit through Dec 2027"*. **Added because that sentence was what `refund_status` held before it had a vocabulary** — a filterable state cannot carry an amount, a date, or a credit that expires, and flattening it to `partial` would have been a regression in what §2.2.10 tells the traveler. Neither column derives from the other |
| `notes` | `text` | Yes | Internal | Agent notes. **Never granted to the client role** |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |
| `archived_at` | `timestamptz` | Yes | Public | — |
| `version` | `integer` | No | Client-visible | Optimistic concurrency |

> **Reclassified September 2026, when `trip_self_select` shipped.** `status`,
> `status_changed_at`, `total_value_cents`, `total_paid_cents`, `cancellation_reason`,
> `refund_status` and `version` were all marked Internal, which §18's legend defines as "not
> customer-facing, Agent-scoped access" — and then Screen 2.1.13 needed to show a traveler
> their own trip, 2.2.1 needs the status and what they have paid, and a cancellation the
> client cannot see the reason for is not a cancellation anybody can act on. The
> classification was describing an agent-only product that this is not. Exactly two fields
> stay Internal and are excluded from the column grant to `authenticated`: `notes`, which is
> where the agent writes what he thinks, and `total_commission_cents`, which is what the
> agency earns and is not the client's number (BRD §10.5). RLS decides which rows; the grant
> is what decides these two columns.

**Relationships:**
- Belongs to Client; denormalizes Agent for query efficiency.
- Has many TripComponents.
- Has 0..1 Itinerary.
- Has many Proposals (versioned over time).
- Has many PaymentMilestones (via trip_id). (CardAuthorizations and CardUseEvents were dropped 2026-10-16, §9.2 and §9.4.)
- Has many Commissions.
- Has many Conversations and Messages (scoped by trip_id).
- Has many Documents (scoped by trip_id).
- Belongs to 0..1 TripGroup (P3).

**Indexes:** index on `(agent_id, status, start_date)`; index on `(client_id, start_date desc)`; index on `(status, end_date)` for "departing in 30 days" worklist.

**Postgres DDL:**

```sql
CREATE TYPE trip_type AS ENUM ('cruise','all_inclusive','multi_destination','group','custom');
CREATE TYPE trip_status AS ENUM ('inquiry','proposal','booked','in_progress','completed','cancelled');

CREATE TABLE trip (
    id                      uuid PRIMARY KEY,
    client_id               uuid NOT NULL REFERENCES client(id),
    agent_id                uuid NOT NULL REFERENCES agent(id),
    title                   text NOT NULL,
    trip_type               trip_type NOT NULL,
    status                  trip_status NOT NULL DEFAULT 'inquiry',
    status_changed_at       timestamptz NOT NULL DEFAULT now(),
    start_date              date,
    end_date                date,
    destinations            text[] NOT NULL DEFAULT '{}',
    traveler_count          integer NOT NULL DEFAULT 1,
    traveler_breakdown      jsonb,
    total_value_cents       bigint NOT NULL DEFAULT 0,
    total_paid_cents        bigint NOT NULL DEFAULT 0,
    total_commission_cents  bigint NOT NULL DEFAULT 0,
    currency                char(3) NOT NULL DEFAULT 'USD',
    template_id             uuid REFERENCES trip_template(id),
    group_id                uuid REFERENCES trip_group(id),
    cancellation_reason     text,
    refund_status           text,
    notes                   text,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),
    archived_at             timestamptz,
    version                 integer NOT NULL DEFAULT 1,
    CHECK (end_date IS NULL OR start_date IS NULL OR end_date >= start_date)
);

CREATE INDEX trip_agent_status_start ON trip (agent_id, status, start_date);
CREATE INDEX trip_client_start       ON trip (client_id, start_date DESC);
CREATE INDEX trip_status_end         ON trip (status, end_date);
```

**Kotlin:**

```kotlin
@Serializable
data class Trip(
    val id: Uuid,
    val clientId: Uuid,
    val agentId: Uuid,
    val title: String,
    val tripType: TripType,
    val status: TripStatus,
    val statusChangedAt: Instant,
    val startDate: LocalDate? = null,
    val endDate: LocalDate? = null,
    val destinations: List<String> = emptyList(),
    val travelerCount: Int = 1,
    val travelerBreakdown: TravelerBreakdown? = null,
    val totalValueCents: Long = 0,
    val totalPaidCents: Long = 0,
    val totalCommissionCents: Long = 0,
    val currency: String = "USD",
    val templateId: Uuid? = null,
    val groupId: Uuid? = null,
    val cancellationReason: String? = null,
    val refundStatus: String? = null,
    val notes: String? = null,
    val createdAt: Instant,
    val updatedAt: Instant,
    val archivedAt: Instant? = null,
    val version: Int = 1
)

@Serializable data class TravelerBreakdown(val adults: Int, val children: Int = 0, val infants: Int = 0)
@Serializable enum class TripType { CRUISE, ALL_INCLUSIVE, MULTI_DESTINATION, GROUP, CUSTOM }
@Serializable enum class TripStatus { INQUIRY, PROPOSAL, BOOKED, IN_PROGRESS, COMPLETED, CANCELLED }
```

### 8.3 TripComponent

**Purpose:** A single bookable element of a trip — flight, hotel night block, cruise sailing, transfer, excursion, insurance policy. All component types share a base table; type-specific data lives in `payload` (jsonb) to avoid an explosion of subtype tables.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `trip_id` | `uuid` | No | Public | FK → Trip |
| `kind` | `component_kind` enum | No | Internal | `flight`, `hotel`, `cruise`, `transfer`, `excursion`, `insurance`, `custom` |
| `supplier_id` | `uuid` | Yes | Public | FK → Supplier (null for `custom`) |
| `display_name` | `text` | No | PII | "Sandals Royal Bahamian, Junior Suite" |
| `start_date` | `date` | Yes | PII | — |
| `end_date` | `date` | Yes | PII | — |
| `start_time` | `time` | Yes | PII | — |
| `end_time` | `time` | Yes | PII | — |
| `location` | `text` | Yes | PII | Free text |
| `confirmation_number` | `text` | Yes | PII | Supplier confirmation |
| `cost_cents` | `bigint` | No | Internal | — |
| `commission_pct` | `numeric(5,2)` | Yes | Internal | Override supplier default |
| `commission_cents` | `bigint` | No | Internal | Computed |
| `currency` | `char(3)` | No | Public | — |
| `payload` | `jsonb` | No | PII | Type-specific (see below) |
| `api_source` | `text` | Yes | Internal | `manual`, `amadeus`, `hotelbeds`, `viator`, etc. |
| `api_reference` | `text` | Yes | Internal | External offer ID for re-pricing |
| `order_index` | `integer` | No | Internal | Display order within trip |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |
| `archived_at` | `timestamptz` | Yes | Public | — |

> **Reclassified September 2026, when `trip_read_policies` shipped.** `kind` and
> `order_index` were marked Internal and are now granted to `authenticated`. A client-facing
> itinerary has to know whether a row is a flight or a hotel to pick an icon and the right
> empty state, and it has to render components in the order the agent arranged them —
> neither discloses anything the itinerary does not already say out loud. Same reasoning as
> the §8.2 note above: the classification was describing an agent-only product.
>
> `payload` stays Internal and is **excluded from the column grant**, which is the decision
> worth recording: the hotel shape below carried `rate_cents_per_night`, so granting the
> blob would have handed back the per-night cost immediately after `cost_cents` was withheld
> for revealing margin. A screen that needs one key from it (seat number, room type) gets a
> server-side key allowlist, not a grant.
>
> **That key is gone as of 2026-09-28 and the decision is unchanged** — see the note under
> Payload shapes. A seat number and an advisor's note are still Internal, and
> `agent_trip_components()` is still the only door onto them; it gained `payload` when
> §3.4.12's edit sheet needed it, which is an AGENT accessor and not a client grant.

**Payload shapes:**

> **Rewritten 2026-09-28, when §3.4.4 – §3.4.12 became the first thing that reads `payload`
> back in order to EDIT it.** What was here before was illustrative and nothing enforced it;
> what is here now is the registry the component sheets actually use, held in
> `supabase/functions/_shared/component.ts` and mirrored in `web/lib/agent/components.ts`.
> `supabase/tests/rls_agent_trip_detail.sql` asserts that no stored key falls outside it.
>
> **Why it had to become exact.** `agent_upsert_trip_component` replaces the blob whole, so
> a key no sheet knows about is not ignored — the form renders an empty field for it and
> the next save writes the empty over it. An aspirational shape in a doc is harmless right
> up until something starts round-tripping the column.
>
> **Six keys were dropped because a column already held the fact**, which is §23's boundary
> applied to data that predates the boundary being written down. `origin`/`destination` and
> `meeting_point` → `location`. `policy_number` → `confirmation_number` (the seed held the
> identical string in both, which is how the whole class was found). `airline`/`provider` →
> `supplier_id`, with `display_name` carrying the itinerary line. `nights` → `start_date` to
> `end_date`. And `rate_cents_per_night` → nowhere: money belongs in a `bigint` column
> beside a currency (CLAUDE.md rule 5), and this one had **already drifted** — 144328 × 7 is
> 1,010,296 against a `cost_cents` of 1,010,300. Four cents, no constraint, nothing anywhere
> to notice. `20260928130000_normalise_component_payload.sql` moves existing rows.
>
> **Keys are `snake_case`,** like every other jsonb in this schema. The first draft of the
> registry was camelCase and the mismatch was silent in the worst way: the edit sheet
> rendered blank over components that had the data.
>
> **`display_name` is the line the client reads** — "AA 1413 · MIA → MBJ", "Allianz OneTrip
> Prime" — not the airline or the provider. Those are `supplier_id`.

Every key below is optional; an unset field is **absent**, never `""`. `notes` is on all
seven kinds. Anything a query needs — filtered, sorted, summed, joined — is a column and
does not appear here (§23).

```json
// kind = flight   · route → location, PNR → confirmation_number
{ "flight_number": "AA 1413", "cabin": "main", "seat": "14A, 14B", "notes": "…" }

// kind = hotel    · property → display_name, city → location, dates → start/end_date
{ "room_type": "Ocean-view suite", "board_basis": "all-inclusive", "notes": "…" }

// kind = cruise   · line → supplier_id, port → location, booking → confirmation_number
{ "ship": "Symphony of the Seas", "itinerary_name": "7-night Eastern Caribbean",
  "cabin": "Balcony 9234", "dining_seating": "early",
  "gratuities_included": true, "notes": "…" }

// kind = transfer · operator → supplier_id, pickup → location
{ "dropoff": "Sandals Royal Bahamian", "vehicle": "Mercedes Vito", "notes": "…" }

// kind = excursion · meeting point → location
{ "duration": "6 hours", "notes": "…" }

// kind = insurance · provider → supplier_id, policy → confirmation_number
{ "plan": "OneTrip Prime", "coverage": "medical, cancellation, baggage", "notes": "…" }

// kind = custom   · the catch-all §3.4.11 and §23's home for a dining reservation
{ "notes": "…" }
```

**Indexes:** index on `(trip_id, order_index)`; index on `(api_reference)` where not null.

### 8.4 Itinerary, ItineraryDay, ItineraryActivity

**Purpose:** Itineraries are the client-facing presentation derived from trip components. They are separately stored (not just derived on the fly) because the agent edits them — adding narrative, "Gyasi's tips", time changes, etc. The trip components are the source of structured data; the itinerary is the polished story.

**Phase:** P1

#### Itinerary

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `trip_id` | `uuid` | No | Public | FK → Trip (1:1) |
| `cover_image_url` | `text` | Yes | Public | — |
| `intro_note` | `text` | Yes | PII | Personal opening from agent |
| `closing_note` | `text` | Yes | PII | — |
| `published_at` | `timestamptz` | Yes | Public | When first published to client |
| `last_published_at` | `timestamptz` | Yes | Public | Most recent publish |
| `version` | `integer` | No | Internal | Increments on save |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

#### ItineraryDay

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `itinerary_id` | `uuid` | No | Public | FK → Itinerary |
| `day_number` | `integer` | No | Public | 1, 2, 3, ... |
| `date` | `date` | No | PII | — |
| `label` | `text` | Yes | PII | "Travel Day", "Sea Day", "Port of Nassau" |
| `summary` | `text` | Yes | PII | One-paragraph overview |
| `weather_forecast` | `jsonb` | Yes | Public | Cached weather (with TTL) |

**Indexes:** unique on `(itinerary_id, day_number)`.

#### ItineraryActivity

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `itinerary_day_id` | `uuid` | No | Public | FK → ItineraryDay |
| `block` | `block_kind` enum | No | Public | `morning`, `afternoon`, `evening`, `all_day` |
| `start_time` | `time` | Yes | PII | — |
| `end_time` | `time` | Yes | PII | — |
| `title` | `text` | No | PII | "Catamaran Snorkel Excursion" |
| `body` | `text` | Yes | PII | Rich description |
| `location` | `text` | Yes | PII | — |
| `address` | `text` | Yes | PII | — |
| `phone` | `text` | Yes | PII | — |
| `confirmation_number` | `text` | Yes | PII | — |
| `gyasis_tip` | `text` | Yes | PII | Special callout |
| `component_id` | `uuid` | Yes | Public | FK → TripComponent if derived from one |
| `order_index` | `integer` | No | Internal | — |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

> **Reclassified September 2026, when `trip_read_policies` shipped.**
> `itinerary_activity.order_index` is granted to `authenticated` — a day whose activities
> render in arbitrary order is not an itinerary.
>
> **`itinerary.published_at` is a load-bearing access boundary, not just a timestamp.** The
> client read policy gates on `published_at IS NOT NULL`, and `itinerary_day` and
> `itinerary_activity` repeat that test rather than merely joining to the parent. The reason
> is the purpose statement above: the itinerary is stored separately *because the agent edits
> it*, so rows exist and are being rewritten for days before anyone means them to be read.
> Without the gate a traveler sees a half-written `intro_note` in Gyasi's voice and
> placeholder confirmation numbers — a copy-exposure defect as much as an access one.
>
> `itinerary.version` stays Internal and is excluded from the grant.

### 8.5 Proposal

**Purpose:** A versioned, client-presentable snapshot of a trip. When the agent sends a proposal, the platform captures a snapshot (components, prices, framing copy) so the client and agent share a single referent — even if the agent later edits the underlying trip.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `trip_id` | `uuid` | No | Public | FK → Trip |
| `version_number` | `integer` | No | Public | Increments per proposal sent for a trip |
| `snapshot` | `jsonb` | No | PII | Full snapshot of trip + components + itinerary |
| `cover_title` | `text` | No | PII | — |
| `cover_image_url` | `text` | Yes | Public | — |
| `opening_note` | `text` | Yes | PII | — |
| `closing_note` | `text` | Yes | PII | — |
| `pricing_valid_until` | `date` | Yes | Internal | — |
| `sent_at` | `timestamptz` | Yes | Public | — |
| `viewed_at` | `timestamptz` | Yes | Internal | First open by client |
| `accepted_at` | `timestamptz` | Yes | Public | — |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**Indexes:** unique on `(trip_id, version_number)`.

### 8.6 TripTemplate

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `agent_id` | `uuid` | No | Public | Owner |
| `name` | `text` | No | Internal | "Sandals Honeymoon 7-Night" |
| `description` | `text` | Yes | Internal | — |
| `trip_type` | `trip_type` enum | No | Internal | — |
| `payload` | `jsonb` | No | Internal | The snapshot. **An explicit allow-list, versioned** — see below |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |
| `archived_at` | `timestamptz` | Yes | Public | — |

**Given a producer 2026-09-28 by §3.4.13.** This table shipped in the initial migration and
sat at zero rows with nothing reading or writing it until then.

**What the payload captures** (Gyasi, 2026-09-28: the bookings plus the day-by-day, not the
payment schedule):

```
{ version: 1, traveler_count, destinations[], intro_note, closing_note,
  components: [{ kind, display_name, supplier_id, start_day, end_day, start_time,
                 end_time, location, cost_cents, commission_pct, commission_cents,
                 currency, payload, order_index }],
  days:       [{ day_number, day_offset, label, summary,
                 activities: [{ block, start_time, end_time, title, body, location,
                                address, phone, gyasis_tip, order_index }] }] }
```

**EVERY DATE IS AN INTEGER OFFSET** from the source trip's `start_date` (`start_day`,
`end_day`, `day_offset`), and apply resolves them against the destination trip's. That is
what lets one pattern produce August dates in August and March dates in March. **Times are
stored verbatim** — a 14:00 check-in is 14:00 in March too.

**An explicit allow-list, per §23's jsonb ruling.** Deliberately NOT captured, each for its
own reason:

| Not captured | Why |
|---|---|
| `confirmation_number` (component and activity) | A booking reference belongs to ONE booking. Carried forward it shows a traveler a confirmation that was never issued to them |
| `api_source` / `api_reference` | Describe this trip's own API booking |
| `itinerary_activity.component_id` | Points at the SOURCE trip's component rows |
| `itinerary_day.date` | Replaced by the offset |
| `weather_forecast` | Per-trip, per-date |
| `cover_image_url`, `published_at`, `last_published_at` | Publication state belongs to a trip, not a pattern |
| payment milestones | Declined — the third option when the scope was chosen |

The migration asserts the first three out of the function body at deploy time, because a
jsonb column has no schema to constrain and the registry is only as real as something that
checks it.

**The payload is NOT editable.** `agent_update_template` takes a name and a description and
nothing else. It is a snapshot of a real trip, and hand-editing a components array is how a
template comes to describe a trip nobody ever booked — which would also break the date
offsets. Re-shaping a pattern means saving a new one.

**`archived_at` is the only delete.** A hard delete would fail outright on any template a
trip has used: `trip.template_id` references this table with no `ON DELETE` clause.

---

### 8.7 Testimonial

**Purpose:** A client's written reflection on a completed trip, captured on Screen 2.2.11 (Past Trip / Memory View). It is the client's own words, so it is theirs until they say otherwise — the status column exists so that nothing reaches a public surface by default.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `client_id` | `uuid` | No | Public | FK → Client |
| `trip_id` | `uuid` | Yes | Public | FK → Trip. Null for a general reflection not tied to one trip |
| `agent_id` | `uuid` | No | Public | FK → Agent (denormalized, for the approval queue) |
| `body` | `text` | No | PII | The client's own words |
| `attribution` | `text` | Yes | PII | How the client wants to be credited ("Jordan H.", "the Hayes family") |
| `rating` | `smallint` | Yes | Public | 1–5, optional. The prompt is a question, not a star widget |
| `status` | `testimonial_status` enum | No | Public | Default `draft` |
| `submitted_at` | `timestamptz` | Yes | Public | When the client sent it to the agent |
| `approved_at` | `timestamptz` | Yes | Public | **Nothing may be published without this** |
| `approved_by_user_id` | `uuid` | Yes | Internal | FK → User (which agent approved) |
| `published_at` | `timestamptz` | Yes | Public | When it went live on a public surface |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**The approval gate is the point.** `draft` → `submitted` → `approved` → `published`, with `declined` as a terminal branch. A row may only be read by an anonymous/public surface when `status = 'published'`, and `published_at` may only be set on a row that already has `approved_at`. This is the same discipline `PUBLIC_CLAIMS_MODE=strict` enforces on the hand-authored testimonials in `web/content/public/proof.ts`: a client's words are a marketing claim, and marketing claims do not ship unreviewed.

**Client write access** is limited to their own rows in `draft` or `submitted`. Once approved, the row is the agency's to publish and the client's to withdraw — withdrawal moves it to `declined` rather than deleting it, so the audit trail survives.

**Voice note:** the prompt is *"What did you carry home from this trip?"* (Design-System §2.4), not "rate your experience". The field is a reflection first and a testimonial second, which is also why `rating` is nullable.

**Indexes:** unique on `(client_id, trip_id)` where `trip_id IS NOT NULL`; index on `(agent_id, status, created_at desc)` for the approval queue; index on `(status, published_at desc)` where `status = 'published'` for the public surface.

---

### 8.8 TripStatusHistory

**Purpose:** One row per trip status transition, append-only. It exists because `trip.status_changed_at` holds only the **latest** transition, so no elapsed-time question can be answered from `trip` alone.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `trip_id` | `uuid` | No | Public | FK → Trip |
| `from_status` | `trip_status` enum | Yes | Public | Null on the row recording the trip's creation. Nothing writes that row yet: see the amendment below |
| `to_status` | `trip_status` enum | No | Public | — |
| `changed_at` | `timestamptz` | No | Public | — |
| `changed_by_user_id` | `uuid` | Yes | Internal | FK → User. Null when a system path moved the trip. No system path writes a row yet: see the amendment below |

**What it unlocks.** Screen 3.2.1's "Inquiry → book" KPI is the elapsed time between a trip's creation and its **first** `booked` row, averaged over the book. `trip.created_at` stands in for the inquiry moment, and the amendment below says why that substitution is sound today and where it stops being sound. 3.11 Reporting wants the same shape for every other pair of stages, and that one needs both ends out of this table. Neither is computable without it, and both were specified before it existed.

**It accumulates forward, and that is worth stating plainly rather than discovering.** A backfill from `trip.status_changed_at` yields exactly one row per trip — its most recent transition — which is not a cycle time and never becomes one. So the KPI is empty until trips have moved through stages *after* this table shipped, and the screen must render that as a real "not enough history yet" state rather than as a zero. Seed data carries synthetic history so the tile can be verified locally without waiting.

**Append-only.** No UPDATE, no DELETE, by the same reasoning as `card_use_event` (§9.4) and `audit_event` (§15): a history somebody can edit answers a different question from the one it appears to answer. Correcting a wrong status is a new transition, not an amendment to an old one.

**Written by exactly one path** — the `agent-trip-status` Edge Function, in the same transaction as the `trip.status` update and alongside the `audit_event` that CLAUDE.md rule 3 requires. The two records are not redundant: `audit_event` is the agency's tamper-evident trail of who did what, and this is a queryable business timeline. Deriving the KPI from `audit_event` would mean teaching a reporting query to parse audit metadata, which couples the analytics surface to the audit schema.

**Amended 2026-09-23, reconciling this section with what shipped.**

**The cycle time anchors on `trip.created_at`, not on a first `inquiry` row.** This section
previously defined the KPI as the span between a trip's first `inquiry` row and its first
`booked` row. `agent_kpis()` reads no inquiry row at all: its `cycle` CTE averages
`first_booked - t.created_at` over trips that have at least one `to_status = 'booked'` row
(`20260919140000_agent_read_surface.sql`). The two definitions agree today, and that is not
luck: `trip.status` defaults to `inquiry`, `quote-request` is the only production path that
inserts a trip and deliberately leaves the default alone, and no client or agent role holds
INSERT on `trip` anywhere in the migrations. Every trip's creation is therefore its inquiry.
The definition above is now the shipped one rather than a second one sitting beside it.

**A trip walked back to `inquiry` is still measured from creation.**
`agent_set_trip_status` enforces no transition whitelist: it rejects only a move to the
status the trip already holds, and `inquiry` is one of the five columns on the §3.2.2 board.
An agent can move a trip backwards, which writes a `to_status = 'inquiry'` row dated after
`created_at`, and the KPI ignores it. A re-opened trip reports one long cycle rather than a
short second one. Recorded rather than changed, because the tile answers "how long from
first contact to a booking" and first contact does not move when a trip re-opens. Cycle time
per attempt is a stage-pair question, which is 3.11's shape and not this tile's. If that
call is ever reversed, the change is a filter in `cycle` plus a matching line here, and it
belongs with 3.11's work rather than on its own.

**The creation row is specified and unbuilt, and it is the stated reason two columns are
nullable.** The intended shape is one row per trip at creation, `from_status` NULL because
there was no prior status and `changed_by_user_id` NULL when a system path created it.
Nothing writes it. `agent_set_trip_status` is the only production writer and always supplies
the trip's current status and the acting agent; `quote-request` inserts the trip and no
history row at all; every seeded row names both. So on every row a production path writes
today both columns are populated, and a consumer that goes looking for the
`from_status`-NULL row to find a trip's inquiry timestamp finds nothing. The write
belongs with the paths that create trips: `quote-request` (Screen Inventory §2.3.8) on the
client side, and §3.4.3 Create New Trip when the agent side ships. Until one of them writes it,
`trip.created_at` is the anchor, and the two column comments in
`20260919130000_agent_pipeline_entities.sql` carry the same unbuilt promise this table does.

**That statement covers production paths and the seed; `changed_by_user_id` has one known
exception and it is a test fixture.** The pgTAP file `supabase/tests/rls_agent_reads.sql`
writes transient history rows twice — in the `booked_month` month-boundary block and in the
booked-twice block beneath it — with a column list that stops at `changed_at`, so those rows
carry a NULL actor. Both blocks delete their rows again inside the same run, and both still
name an explicit `from_status`, so nothing above changes. It is recorded because the
paragraph above otherwise reads as licence to put `NOT NULL` on `changed_by_user_id`: that
would fail those inserts, and it would foreclose the creation row this section is holding
the column open for. `from_status` is the stronger of the two — no path anywhere, production
or fixture, writes a row without it yet.

**Indexes:** index on `(trip_id, changed_at)` for a single trip's timeline; index on `(to_status, changed_at)` for the cross-book aggregates 3.2.1 and 3.11 run.

---

## 9. Payment Domain

This domain is governed by PCI DSS SAQ A constraints (see Section 18). No card primary account number (PAN) is ever stored. All "card" entities here reference a Stripe-issued token; the only locally-stored card data is metadata Stripe explicitly returns (brand, last 4, expiration).

> **Amended 2026-10-16 — the card side of this domain is retired. Only §9.5 is current.**
> The paragraph above is superseded. Ruled by Gyasi on 2026-10-16 (§3.6 grilling):
>
> - **The app never holds a card.** No Stripe, no vault, no token, no card reveal. Stripe
>   never returns a full card number for a stored card, so the planned "reveal" could not
>   exist, and a vault that can show a number to a person costs more than the business can
>   carry. The app now holds no cardholder data at all, which puts it outside PCI scope.
> - **Clients pay suppliers through links.** Each payment milestone (§9.5) can carry one pay
>   link: the supplier's own payment page, or a Travefy invoice that passes along supplier
>   cost only (BRD §10.5).
> - **§9.1 to §9.4 are kept below as a record only.** Their tables (`payment_card`,
>   `card_authorization`, `authorization_request`, `card_use_event`) are dropped by
>   migration. Production was checked read-only on 2026-10-16 and all four held 0 rows, so
>   nothing is lost. Their enums (`card_status`, `card_auth_status`,
>   `auth_request_status`) go with them. Do not build against anything in §9.1 to §9.4.

### 9.1 PaymentCard (Retired 2026-10-16)

> **Retired 2026-10-16. This table is dropped by migration and must not be built against.**
> It held a Stripe token for a client's card. The app no longer holds cards in any form
> (§9 note above), so there is nothing for it to store. Production held 0 rows when checked
> on 2026-10-16. The fields below are kept only as a record of what existed.

**Purpose:** A tokenized payment method on file. The platform holds a Stripe `PaymentMethod` ID; Stripe holds the actual PAN. Every PaymentCard belongs to a Client (the cardholder) and may be authorized for one or more Trips via CardAuthorization.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `client_id` | `uuid` | No | Public | FK → Client |
| `stripe_payment_method_id` | `text` | No | Tokenized | The opaque token (e.g., `pm_1Nx...`) |
| `stripe_customer_id` | `text` | No | Tokenized | Stripe Customer object for this client |
| `brand` | `text` | No | Public | `visa`, `mastercard`, `amex`, ... |
| `last4` | `char(4)` | No | Public | Last 4 digits (Stripe returns this) |
| `exp_month` | `smallint` | No | Public | 1–12 |
| `exp_year` | `smallint` | No | Public | YYYY |
| `nickname` | `text` | Yes | PII | Client-supplied label |
| `consent_recorded_at` | `timestamptz` | No | Internal | When client consented to storage |
| `status` | `card_status` enum | No | Internal | `active`, `revoked`, `expired`, `failed` |
| `revoked_at` | `timestamptz` | Yes | Internal | — |
| `revoked_reason` | `text` | Yes | Internal | — |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**Indexes:** index on `(client_id, status)`; unique on `(stripe_payment_method_id)`.

**Postgres DDL:**

```sql
CREATE TYPE card_status AS ENUM ('active','revoked','expired','failed');

CREATE TABLE payment_card (
    id                          uuid PRIMARY KEY,
    client_id                   uuid NOT NULL REFERENCES client(id),
    stripe_payment_method_id    text NOT NULL UNIQUE,
    stripe_customer_id          text NOT NULL,
    brand                       text NOT NULL,
    last4                       char(4) NOT NULL,
    exp_month                   smallint NOT NULL CHECK (exp_month BETWEEN 1 AND 12),
    exp_year                    smallint NOT NULL,
    nickname                    text,
    consent_recorded_at         timestamptz NOT NULL,
    status                      card_status NOT NULL DEFAULT 'active',
    revoked_at                  timestamptz,
    revoked_reason              text,
    created_at                  timestamptz NOT NULL DEFAULT now(),
    updated_at                  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX payment_card_client_status ON payment_card (client_id, status);
```

**Kotlin:**

```kotlin
@Serializable
data class PaymentCard(
    val id: Uuid,
    val clientId: Uuid,
    val stripePaymentMethodId: String,   // never displayed in UI
    val stripeCustomerId: String,
    val brand: String,
    val last4: String,
    val expMonth: Int,
    val expYear: Int,
    val nickname: String? = null,
    val consentRecordedAt: Instant,
    val status: CardStatus,
    val revokedAt: Instant? = null,
    val revokedReason: String? = null,
    val createdAt: Instant,
    val updatedAt: Instant
)

@Serializable
enum class CardStatus { ACTIVE, REVOKED, EXPIRED, FAILED }
```

### 9.2 CardAuthorization (Retired 2026-10-16)

> **Retired 2026-10-16. This table is dropped by migration and must not be built against.**
> It recorded a client's consent to let the advisor charge a stored card. With no stored
> card there is nothing to consent to: the client pays the supplier directly through the
> milestone's pay link (§9.5). Production held 0 rows when checked on 2026-10-16. The same
> migration takes the `card_authorization` branch out of `sweep_dated_promises()`. The
> amendment and fields below are a record only.

**Purpose:** A client's consent to use a stored card for a specific trip up to a spending limit. The agent cannot use a card for a trip without an active authorization. Authorizations expire automatically.

> **Amended 2026-09-28 — "expire automatically" had no mechanism until now.** `expires_at` is
> `NOT NULL` so every row carries the date, and nothing anywhere in the repository ever wrote
> `'expired'` or `'exhausted'` to `status`. An authorization past its expiry read `active`
> forever.
>
> That is worse than a stale display, because `card_auth_active_per_trip` is a UNIQUE index
> partial on `status = 'active'`: a stale row **blocks** a new authorization for the same card
> and trip, so the traveler is asked to authorize again and cannot. `sweep_dated_promises()`
> (`20260930160000`) now promotes `active → expired` daily. It leaves `revoked` alone, because
> that is somebody's decision and a sweep must not overwrite it with a weaker word.
>
> **`exhausted` still has no producer, deliberately.** It depends on `amount_used_cents`,
> which depends on `card_use_event`, which has no writer at all — §3.6.5 "Log Card Use" is
> the screen that writes it and §3.6 is unbuilt. Guessing at it here would be inventing
> spend. See the note on `amount_used_cents` below.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `payment_card_id` | `uuid` | No | Public | FK → PaymentCard |
| `trip_id` | `uuid` | No | Public | FK → Trip |
| `spending_limit_cents` | `bigint` | No | Internal | Max total chargeable |
| `amount_used_cents` | `bigint` | No | Internal | Running total. **No producer, and it is an INPUT rather than a display figure:** the traveler's remaining spend is `spending_limit_cents − amount_used_cents`. Its source, `card_use_event`, has no writer at all; §3.6.5 "Log Card Use" is the screen that writes both. Same shape as `trip.total_paid_cents` was before `20260929100000`, and it must not be given a trigger before `card_use_event` has a producer, or the trigger will compute over an empty table and report a confident full balance |
| `expires_at` | `timestamptz` | No | Internal | Auto-expire date |
| `status` | `card_auth_status` enum | No | Internal | `active`, `revoked`, `expired`, `exhausted` |
| `revoked_at` | `timestamptz` | Yes | Internal | — |
| `revoked_by_user_id` | `uuid` | Yes | Public | Who revoked (client or system) |
| `consent_payload` | `jsonb` | No | Internal | Snapshot of the consent text shown |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**Indexes:** unique on `(payment_card_id, trip_id) where status = 'active'`; index on `(trip_id, status)`.

### 9.3 AuthorizationRequest (Retired 2026-10-16)

> **Retired 2026-10-16. This table is dropped by migration and must not be built against.**
> It tracked a link asking the client to authorize a card. Its replacement is not a table:
> the advisor's "Send Payment Link" posts a message in the trip thread (§12.2), and that
> message is the record. Production held 0 rows when checked on 2026-10-16. The fields below
> are a record only.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `trip_id` | `uuid` | No | Public | FK → Trip |
| `client_id` | `uuid` | No | Public | FK → Client |
| `requesting_agent_id` | `uuid` | No | Public | FK → Agent |
| `proposed_limit_cents` | `bigint` | No | Internal | — |
| `proposed_expiry` | `date` | No | Internal | — |
| `personal_note` | `text` | Yes | PII | Agent's message to the client |
| `token_hash` | `text` | No | Tokenized | Single-use link hash |
| `status` | `auth_request_status` enum | No | Internal | `pending`, `completed`, `expired`, `cancelled` |
| `completed_card_authorization_id` | `uuid` | Yes | Public | FK → CardAuthorization on success |
| `sent_at` | `timestamptz` | No | Public | — |
| `completed_at` | `timestamptz` | Yes | Public | — |
| `expires_at` | `timestamptz` | No | Internal | Link expiration |

### 9.4 CardUseEvent (Retired 2026-10-16)

> **Retired 2026-10-16. This table is dropped by migration and must not be built against.**
> It logged each time the advisor charged a stored card. The app no longer charges cards.
> Its job, a record of each payment, now lives on the milestone itself (`paid_at`,
> `paid_cents`, `paid_reference`, `paid_note`, §9.5) plus the `payment_milestone.*` audit
> rows. Production held 0 rows when checked on 2026-10-16. The open `client_flag_status`
> question below dies with the table. The fields and amendment below are a record only.

**Purpose:** Append-only log of every use of a stored card to pay a supplier. This is the audit surface for the supplier-pay workflow.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `card_authorization_id` | `uuid` | No | Public | FK → CardAuthorization |
| `payment_card_id` | `uuid` | No | Public | FK → PaymentCard (denormalized) |
| `trip_id` | `uuid` | No | Public | FK → Trip (denormalized) |
| `agent_user_id` | `uuid` | No | Public | FK → User (the agent who used it) |
| `supplier_id` | `uuid` | Yes | Public | FK → Supplier |
| `supplier_name_snapshot` | `text` | No | PII | In case Supplier record changes |
| `amount_cents` | `bigint` | No | Client-visible | Amended 2026-09-17 — see below |
| `currency` | `char(3)` | No | Public | — |
| `reference_number` | `text` | Yes | PII | Supplier confirmation/auth code |
| `justification` | `text` | No | Internal | Agent-entered reason at time of reveal |
| `receipt_document_id` | `uuid` | Yes | Public | FK → Document (uploaded receipt) |
| `client_flag_status` | `text` | No | Internal | `not_flagged`, `flagged`, `resolved` — but see the append-only conflict below |
| `client_flagged_at` | `timestamptz` | Yes | Internal | — |
| `created_at` | `timestamptz` | No | Public | — |

**Append-only:** no UPDATE, no DELETE.

**Amended 2026-09-17, while building Screen Inventory §2.4.**

**`amount_cents` was classified Internal.** It is the amount charged to the traveler's own
card, and Screen 2.4.5 exists to show them exactly that — BRD §10.3 makes per-use transparency
part of the SAQ A trust posture, and the BRD outranks this document. Reclassified
client-visible. `justification` stays Internal: it is the agent's reason, written for the
audit trail rather than for the traveler.

**The append-only rule and `client_flag_status` contradict each other, and this is not yet
resolved.** Three values — `not_flagged`, `flagged`, `resolved` — describe a lifecycle that
only UPDATEs can produce, on a table this section, the DDL comment on `card_use_event`, and
`.claude/skills/rls-policy/SKILL.md` all call append-only with no UPDATE.

One of the two has to give, and the choice is a decision rather than an implementation detail:

* a separate append-only `card_use_flag` table, where a flag and its resolution are two rows
  and the ledger stays untouched — consistent with everything already written; or
* an explicit narrowing of the append-only claim to exclude exactly these two columns, which
  keeps the read simple and makes "append-only" mean "append-only except here".

Until it is settled, Screen 2.4.6's "Flag as unfamiliar" renders disabled with a reason.
Writing an UPDATE against a ledger three documents call append-only is not a decision a screen
build should make quietly. Both flag columns are also classified Internal, which cannot be
right either — a traveler who flags a charge and then cannot see that they flagged it has been
given a control that appears to do nothing. That goes with the same ruling.

**Indexes:** index on `(card_authorization_id, created_at desc)`; index on `(payment_card_id, created_at desc)`; index on `(trip_id, created_at desc)`.

---

### 9.5 PaymentMilestone

**Purpose:** The supplier payment schedule for a trip — deposit, any interim payments, and the final balance — so the client can see what is due and when. This is what Screen 2.2.3 renders as its payment timeline, and it is what finally gives `trip.total_paid_cents` a producer.

**Phase:** P1

**This is not an invoice, and it is not in PCI scope.** Two things it deliberately is not:

> **Amended 2026-10-16 — the milestone can now carry a pay link to the supplier.** The two
> bullets below replace the earlier text, which said there was "no pay now action" and
> pointed at the card authorization flow in §9.2. §9.2 is retired, and the client now pays
> the supplier through a link on the milestone.

- **Not a bill from Story-Tail Adventures.** BRD §10.5 prohibits client-facing billing: the agency is not the merchant of record and charges the client nothing. These rows describe what the *supplier* expects and when. A milestone may carry a pay link (`pay_url`), but that link always goes to the **supplier**: either the supplier's own payment page, or a Travefy invoice Gyasi makes when the supplier has no page of its own. A Travefy invoice may only pass along supplier cost, never a planning, consultation or service fee (BRD §10.5). The app stores only the link; what goes on that invoice is Gyasi's call in Travefy. There is still no amount owing *to us*, no merchant fields, and no money moves through this app.
- **Not cardholder data.** No card number, no token, no Stripe reference, no card FK. The client types their card into the supplier's own site, never into ours. It lives in this domain because a reader looking for "payments" looks here, and it is outside PCI scope entirely.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `trip_id` | `uuid` | No | Public | FK → Trip |
| `kind` | `payment_milestone_kind` enum | No | Public | `deposit`, `interim`, `final` |
| `label` | `text` | No | Public | Client-facing ("Deposit", "Second payment") |
| `amount_cents` | `bigint` | No | Public | Client-visible by design — it is what the supplier expects |
| `currency` | `char(3)` | No | Public | — |
| `due_date` | `date` | Yes | Public | Null while the supplier has not set one |
| `paid_at` | `timestamptz` | Yes | Public | — |
| `paid_cents` | `bigint` | No | Public | Default 0. Partial payments happen |
| `status` | `payment_milestone_status` enum | No | Public | Default `scheduled` |
| `order_index` | `integer` | No | Public | Display order; ties are broken by `due_date` |
| `pay_url` | `text` | Yes | Public (client reads) | **Added 2026-10-16.** The one pay link for this milestone: the supplier's payment page or a Travefy invoice. `https://` only, at most 2,048 characters, no user name or password part (CHECK). Advisor writes, client reads. NULL means no link yet. See "Pay link and paid record" below |
| `paid_reference` | `text` | Yes | Public (client reads) | **Added 2026-10-16.** The supplier's confirmation or reference number for the payment, set when the advisor marks it paid. 1 to 100 characters, trimmed (CHECK) |
| `paid_note` | `text` | Yes | Internal | **Added 2026-10-16.** The advisor's own note on the payment. 1 to 1,000 characters, trimmed (CHECK). **Never shown to the client**: left out of the client column grant |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

#### Pay link and paid record (added 2026-10-16)

Ruled by Gyasi on 2026-10-16 (§3.6 grilling). Written here before any migration, so the
build follows this text.

**One link per milestone, not per booking.** One trip can have two suppliers, each with its
own deposit, so the link sits on the milestone. It is optional: a milestone with no link
still shows its amount and date as before.

**There is no `pay_url_label` column, on purpose.** The button text comes from the
milestone's own `label` ("Pay deposit", "Pay final balance"). The site name the client sees
(for example `royalcaribbean.com`) is **worked out from the link's host at display time**:
the host in lower case, with a leading `www.` removed, shown in its ASCII (punycode) form so
a look-alike domain cannot pass as the real one. A stored label could say one site while the
link goes to another. A name taken from the link itself cannot.

**Postgres DDL (the migration's shape):**

```sql
ALTER TABLE public.payment_milestone
    ADD COLUMN pay_url        text,
    ADD COLUMN paid_reference text,
    ADD COLUMN paid_note      text,

    -- https only, a host with no user:password@ part, no spaces or control characters.
    ADD CONSTRAINT payment_milestone_pay_url_https CHECK (
        pay_url IS NULL OR (
            char_length(pay_url) <= 2048
            AND pay_url ~ '^https://[^/?#@[:space:]]+([/?#].*)?$'
            AND pay_url !~ '[[:space:][:cntrl:]]'
        )
    ),
    ADD CONSTRAINT payment_milestone_paid_reference_shape CHECK (
        paid_reference IS NULL OR (
            char_length(paid_reference) BETWEEN 1 AND 100
            AND paid_reference = btrim(paid_reference)
        )
    ),
    ADD CONSTRAINT payment_milestone_paid_note_shape CHECK (
        paid_note IS NULL OR (
            char_length(paid_note) BETWEEN 1 AND 1000
            AND paid_note = btrim(paid_note)
        )
    );

-- The client grant widens by two columns. paid_note stays out.
GRANT SELECT (pay_url, paid_reference) ON public.payment_milestone TO authenticated;
```

The CHECK is the last line of defense. The Edge Function checks first, with `new URL()`: it
refuses anything whose protocol is not `https:`, that has a user name or password, or that
has no host, and it stores the parsed `href` so what is saved is what was checked.

**No card numbers, ever.** `pay_url`, `paid_reference` and `paid_note` are refused (not
masked) if they hold a card-shaped run of 13 to 19 digits (the rule in §18.1a, which the
§12.7 and §12.8 maskers share) **that also passes the Luhn check**. The Luhn step lets a long supplier reference through when it is
not a card number. Here the advisor is typing, so the right answer is to say no and say why,
rather than quietly mask.

**Who can write.** Only the advisor who owns the trip, and only through SECURITY DEFINER
functions that `service_role` alone can execute, called from the `agent-trip` Edge Function
the way the §3.4.15 milestone writes already are. Clients have no write path to this table
at all (the client role holds `SELECT` on named columns and nothing else).

- **`pay_url`**: a new `agent_set_milestone_pay_url(trip_id, agent_id, milestone_id,
  pay_url)`. NULL removes the link. Setting the same value is a no-op and writes nothing.
- **`paid_reference`, `paid_note`**: `agent_set_milestone_paid` widens to take both. They are
  written with `status`, `paid_cents` and `paid_at` in the same call (screen 3.6.5 Mark
  Paid: amount, date, confirmation number, note), and cleared when the advisor moves a
  milestone back to `scheduled`. `agent_upsert_payment_milestone` (the schedule edit) still
  touches none of the paid fields.

**Every change writes an `audit_event` row, in the same transaction as the write.** A link
swapped without a trace could send a client's money to the wrong place, so the link is
treated like money. Like the commission writes, the SQL function writes the audit row itself
(`target_entity = 'payment_milestone'`, `target_id` = the milestone), so the change and its
record cannot come apart. A no-op writes neither.

| `event_type` | When | `metadata` |
|---|---|---|
| `payment_milestone.link_set` | `pay_url` goes from NULL to a link | `trip_id`, `pay_url`, the derived host |
| `payment_milestone.link_changed` | `pay_url` goes from one link to another | `trip_id`, `old_pay_url`, `new_pay_url`, both hosts |
| `payment_milestone.link_removed` | `pay_url` goes from a link to NULL | `trip_id`, `old_pay_url`, the old host |
| `payment_milestone.marked_paid` | the advisor records a payment (status `paid`, or a change to `paid_cents`, `paid_at`, `paid_reference` or `paid_note`) | `trip_id`, old and new `paid_cents`, `paid_at`, whether a reference and a note are present |
| `payment_milestone.marked_waived` | status becomes `waived` | `trip_id`, prior status |
| `payment_milestone.payment_cleared` | a `paid` or `waived` milestone goes back to `scheduled` | `trip_id`, prior status and `paid_cents` |

`paid_note` itself is never copied into audit metadata, only whether one exists. Screen 3.6.6
Payment History reads these rows for one trip and lists every paid mark and link change.

**The client's "I've paid" is a message, never a write here.** On the client side, a
milestone with a link shows a button that opens the link in a new tab or browser, the site
name, and a line saying the money goes straight to the supplier on their own site. When the
client taps "I've paid", the app posts a message in the trip's thread (§12.2) for the advisor
to check. It changes nothing on this table. Only the advisor marks a milestone paid. A
`paid` or `waived` milestone shows no button.

**Sending the link.** Screen 3.6.2 Send Payment Link posts a message in the trip thread using
the Payment reminder template, which fills `{{payment.link}}` from `pay_url` (§12.4). The
message is the record that it was sent; there is no separate "request" row.

> **`total_paid_cents` got its producer on 2026-09-29, and had none before that.** The
> purpose line above promised one when this entity was added; five accessors read the column
> and nothing wrote it, so 20 trips claimed $81,390 of payments with no schedule behind them
> and two of the three that had a schedule contradicted it. `20260929100000` adds the
> trigger and backfills. **Only `paid_cents` feeds it** — `amount_cents` is what the supplier
> expects, and conflating the two is the error that made an overdue balance read as paid.
> A `waived` milestone contributes nothing, which is the distinction this entity exists for.

**Why `status` is stored rather than derived.** `overdue` could be computed from `due_date < today`, but the agent needs to be able to suppress it — a supplier who has verbally extended a deadline should not produce a red row on the client's dashboard. `waived` exists for the same reason: suppliers do forgive milestones, and a waived one is not the same as a paid one.

> **Amended 2026-09-28 — the sweep exists now, and suppression has a defined carrier.**
> The index note below named "the agent-side overdue sweep" as the reason `(status, due_date)`
> is indexed. The index was built; **the sweep was never written**, so a milestone whose due
> date passed stayed `scheduled` forever and the red state never fired on its own — on the
> client dashboard, on the agent worklist, or on §3.4.15's table, all of which already accept
> `overdue`. The only `overdue` row anywhere was hand-typed into the seed.
>
> `public.sweep_dated_promises()` (`20260930160000`) runs daily at 06:10 and promotes
> `scheduled → overdue` once `due_date < current_date`. It **only ever promotes**, and never
> touches `paid` or `waived`.
>
> **Suppression is expressed by moving the due date.** That needs no new column, because
> moving the date is literally what a verbally extended deadline is: the advisor edits the
> milestone in §3.4.15, and the sweep then has nothing to match. A job must not argue with an
> advisor who has already said what they mean, which is why the sweep never demotes an
> `overdue` row either. `constraints_commission.sql` asserts all four cases: promoted,
> waived-left-alone, due-today-is-not-late, and date-moved-is-not-promoted.

**`amount_cents` is Public, unlike `trip_component.cost_cents`.** The distinction is real: `cost_cents` is what the agency paid, which reveals margin; this is what the client's trip costs them on a given date, which they are entitled to know and which the itinerary already implies.

**Indexes:** index on `(trip_id, order_index)`; index on `(status, due_date)` for the agent-side overdue sweep.

> **Amended 2026-10-16, as built (migration `20261021120000_supplier_pay_links.sql`).**
> Three details the spec above left open:
>
> - **Date paid.** `agent_set_milestone_paid` also takes `p_paid_on date` (Mark Paid has a
>   "Date paid" field). A future date is refused. Both writes also take the actor, IP and user
>   agent so the audit row names who did it.
> - **Keeping a reference.** On `paid` or `waived`, a NULL `p_paid_reference` / `p_paid_note`
>   keeps what is stored and an empty string clears it, so the §3.4.15 status toggle cannot
>   wipe a confirmation number. Both clear when the milestone returns to `scheduled` or
>   `overdue`. A `scheduled` and `overdue` swap (no money moves) keeps the existing
>   `payment_milestone.status_changed` event.
> - **Payment History read.** `agent_trip_payment_history(p_trip_id)` returns the trip's
>   `payment_milestone.*` audit rows newest first. Like `agent_client_activity` it is granted
>   to `authenticated` and checks the advisor with `current_agent_id()` (the web app has no
>   service-role key); a client gets zero rows. Each audit row stores the milestone's label, so
>   a deleted milestone still reads by name. The note text is never copied into audit
>   metadata, only whether one exists.
>
> - **The card-number guard (after review).** A run is ASCII digit groups joined by up to
>   three spaces, dots, dashes or no-break / thin spaces; every span of whole groups that joins
>   to 13 to 19 digits is Luhn-checked, so a short number in front or letters touching the
>   digits cannot hide a card. The same rule lives in `text_has_card_digits`,
>   `_shared/cardDigits.ts` and web `lib/trips/payLink.ts`, and the maskers share it (§18.1a). It is a guard, not a full filter: a
>   card typed with a wrong digit fails Luhn and is not caught.
> - **Named hosts only.** `pay_url`'s host must be a dotted name (no IP literal, bare word or
>   `localhost`), because the client is shown the host as the reason to trust the link.

---

## 10. Commission Domain

### 10.1 Commission

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `trip_id` | `uuid` | No | Public | FK → Trip |
| `component_id` | `uuid` | Yes | Public | FK → TripComponent (if commission is per-component) |
| `agent_id` | `uuid` | No | Public | FK → Agent |
| `supplier_id` | `uuid` | No | Public | FK → Supplier |
| `gross_booking_cents` | `bigint` | No | Internal | What the **supplier transaction** totalled. NOT the trip total: a trip carries lines from several suppliers and lines that pay nothing |
| `commission_pct` | `numeric(5,2)` | No | Internal | 0–100, enforced |
| `expected_commission_cents` | `bigint` | No | Internal | **Exactly `round(gross_booking_cents × commission_pct / 100)`, enforced by CHECK since 20260930150000.** This field said "Computed" from the start and nothing computed it |
| `processing_fee_cents` | `bigint` | No | Internal | What the host agency deducts before depositing (Gyasi, 2026-09-28). Its own column so the line above can stay exact; §3.7.6 renders `expected − fee − received`, and a non-zero remainder is the discrepancy to chase |
| `received_commission_cents` | `bigint` | No | Internal | What actually arrived. Becomes a tax figure |
| `currency` | `char(3)` | No | Internal | Matches its trip's. Added 20260930150000: this was the one money table with no currency column, a quiet exception to the cents-plus-currency rule that only worked while `agent_kpis()` inferred it through a join it no longer makes |
| `payment_terms` | `commission_payment_terms` enum | No | Internal | `at_booking`, `after_travel`. An enum since 20261011120000; free text before that, which no date could be computed from |
| `payment_lag_days` | `integer` | No | Internal | Days after the booking (`at_booking`) or after travel ends (`after_travel`) that the supplier pays. 0–365. Dates 3.7.3's "expected payment" and §3.7.7's cash-in calendar |
| `version` | `integer` | No | Public | Optimistic lock (§20.4). Every write bumps it; a write naming a different version is refused as stale |
| `archived_at` | `timestamptz` | Yes | Public | Soft removal of a line entered by mistake, **only if the line was never on the record** (`on_record_at IS NULL`; Gyasi, 2026-10-11). Removed lines leave every reader; the row and its audit trail stay |
| `on_record_at` | `timestamptz` | Yes | Public | When the line first left `expected` or got an `inteletravel_reference`. **Set once by the `commission_on_record` trigger and never cleared**, so the remove rule tests HISTORY, not the current state. Review found a received line could otherwise be edited back to expected, its reference blanked, and removed. A guard on the row's own past, not the derive-from-components trigger this section warns against |
| `status` | `commission_status` enum | No | Internal | `expected`, `invoiced`, `received`, `disputed`, `lost` |
| `received_at` | `date` | Yes | Internal | When the deposit hit |
| `inteletravel_reference` | `text` | Yes | Internal | Matching ID from Inteletravel report |
| `import_id` | `uuid` | Yes | Public | FK → CommissionImport |
| `notes` | `text` | Yes | Internal | — |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**Indexes:** index on `(agent_id, status, received_at)`; index on `(trip_id)`; index on `(supplier_id, status)`; **partial unique index on `(agent_id, inteletravel_reference) WHERE inteletravel_reference IS NOT NULL`** — the natural key §3.7.5's CSV import reconciles on, partial because most rows never get one.

**This is the reconciliation ledger, NOT the commission forecast, and they are two numbers on purpose.** Screen 3.2.1's "Commission expected" KPI derives from `trip.total_commission_cents`, which the `20260928100000` trigger maintains as the sum of each trip's component commission. This table records what was invoiced to and paid by Inteletravel.

Sourcing the forecast from here was a real defect, fixed in `20260930140000`. The two grains do not match: the ledger is per supplier line, the forecast is per trip, and against the seed the ledger covered 6 of 22 revenue trips. Trip 40 disagreed with itself by $223.04 — a flat 12% over a trip total that includes two flights correctly recorded at 0% — while $4,819.20 of committed margin on three *booked* trips was invisible because they had no ledger row at all.

**Do not give this table a trigger.** Screen 3.7.6 reconciles a stored claim against what was actually paid, and the prototype draws a row reading *"Expected $1,020 — Sandals applied 14% not 15%"*. A value derived from components can only ever agree with its own children: correct the component and the discrepancy evaporates, taking that screen's reason to exist with it. 3.7.4 is likewise a Save form "for trips booked outside the platform", and 3.7.6 shows money arriving with no matching trip at all.

**A trip with no row here has not been invoiced yet. That is a state, not a gap** — 16 of 22 revenue trips in the seed are deliberately in it.

**Producers.** §3.7.3 (edit, mark received, remove) and §3.7.4 (manual entry) since 20261011120000, through `agent_create_commission`, `agent_update_commission`, `agent_record_commission_payment` and `agent_remove_commission` — service-role only, reached through the `agent-commission` Edge Function. §3.7.6 (reconciling an imported Inteletravel statement) since 20261012120000, through `agent_reconcile_commission_import` (see §10.2). §3.4.16 (cancelling a trip) since 20261014120000, through `agent_cancel_trip`: it marks Lost only the lines the advisor confirmed in the cancel dialog, each still Expected or Invoiced at the version the dialog showed (Gyasi, 2026-10-12: offered, on by default). A stage change never touches the ledger otherwise.

**Every write records its `audit_event` in the same transaction** (`commission_audit()`), the first writes on the agent surface to do so: a failed audit insert takes the change with it. The edit audits before AND after for every financial field; notes are recorded only as changed or not, never their text. The export (`agent_export_commission`) writes one `commission.exported` row with its filters and row count in the same call that returns the rows (§18.3, "any bulk client list export").

**Status moves.** Create starts at `expected` or `invoiced`. The edit moves among `expected`, `invoiced` and `lost`; `received` and `disputed` are reached only through the payment write, which takes the amount, the fee and a date that is not in the future (in the advisor's zone), and refuses `received` for $0. A cancellation can also move `expected` or `invoiced` to `lost` (§3.4.16, `agent_cancel_trip`), one `commission.updated` audit row per line with `via: trip_cancelled` and the trip id, in the cancel's own transaction; a line no longer as the dialog showed it is skipped. Moving the trip back out of `cancelled` reopens nothing: each line is reopened by the edit. A line closed this way is on the record (`on_record_at` is stamped when a line first leaves `expected`), so it can no longer be removed, only edited; and a line the dialog did not list (added after it opened, or past the 100 it lists) stays open. A paid line moved back by the edit has its payment cleared **only when the caller passes `p_clear_payment`** (the screen's required "clear the recorded payment" checkbox); otherwise the outcome is `payment_would_clear` and nothing changes. The audit keeps what was cleared.

**The export returns one `jsonb` array**, not a row set: PostgREST caps every RPC row set at `max_rows` (1,000), and a capped export arrived short while its audit row counted every line.

**Readers, built 2026-10-11 (§3.7 Stage 1):** `agent_commission_ledger()`, `_ledger_summary()`, `_ledger_suppliers()`, `agent_commission_dashboard()` and `agent_commission_monthly()`. SECURITY DEFINER accessors, as §3.2 to §3.4 read everything else, and **not RLS policies**: this table has been service-role-only since the payment-domain lockdown revoked every client-role privilege on it, and a policy would only work alongside a table grant that lockdown exists to prevent. Each one requires BOTH `commission.agent_id` and the trip's `agent_id` to be the caller, because nothing in the schema makes the two agree. Lines on archived trips are included — a commission line is a tax record (§18.5) — and the accessors flag them rather than drop them. Since 20261011120000 all of them, plus 3.7.3's `agent_commission_line()`, read through one scope function, `commission_lines_for_current_agent()`, which holds the two-agent-id test and excludes removed lines in one place.

**`payment_terms` was out of spec until 20261011120000** — free text such as `'60 days after travel'` against the documented pair. It is now the enum plus `payment_lag_days`, which is what §3.7.7's cash-in calendar needed. Production held no rows when it changed.

### 10.2 CommissionImport

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `agent_id` | `uuid` | No | Public | FK → Agent. Added 20261012120000: every other §3.7 row is scoped by agent, and `imported_by_user_id` alone names a login, not a book |
| `imported_by_user_id` | `uuid` | No | Public | FK → User (agent) |
| `source` | `text` | No | Internal | `inteletravel_csv` (extensible) |
| `original_filename` | `text` | No | Internal | — |
| `document_id` | `uuid` | No | Public | FK → Document (the stored CSV, kind `csv_import`, in the private `commission-statements` bucket). NOT NULL since 20261012120000 |
| `checksum_sha256` | `bytea` | No | Internal | Of the file as uploaded. **Unique per agent among imports that are not discarded**, so the same statement cannot be imported twice |
| `headers` | `text[]` | No | Internal | The CSV's header row, in order |
| `column_map` | `jsonb` | No | Internal | Platform field → header index, e.g. `{"reference": 0, "received": 3}`. Guessed at upload (from the advisor's last statement first, then from the header names); confirmed on the mapping screen |
| `statement_date` | `date` | Yes | Internal | The paid-on date for every row, when no column carries one |
| `status` | `commission_import_status` enum | No | Internal | `mapping` → `review` → `reconciled`; or `discarded` |
| `version` | `integer` | No | Public | Optimistic lock: every map, decision, reconcile and discard bumps it |
| `total_rows` | `integer` | No | Internal | Data rows in the file, 1 to 1,000 |
| `matched_rows` | `integer` | No | Internal | Rows tied to a ledger line (while in review: the matcher's count; once reconciled: lines paid, lines created, and rows already recorded) |
| `unmatched_rows` | `integer` | No | Internal | The rest |
| `period_start` | `date` | Yes | Internal | The statement period: the earliest paid-on date among its rows |
| `period_end` | `date` | Yes | Internal | — |
| `reconciled_at` | `timestamptz` | Yes | Public | When "Mark as reconciled" applied it |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**Built 20261012120000 (§3.7 Stage 3).** Producers: the `commission-import` Edge Function, through service-role SQL functions `agent_upload_commission_statement`, `agent_map_commission_import`, `agent_resolve_commission_import_row`, `agent_reconcile_commission_import` and `agent_discard_commission_import`. Readers: `agent_commission_imports()`, `agent_commission_import()`, `agent_commission_import_rows()` and `agent_commission_import_candidates()`, SECURITY DEFINER accessors like the rest of §3.7. No client role can read or write the table.

**Gyasi's rulings (2026-10-11):**
- **CSV only.** Inteletravel gives a CSV download; no spreadsheet parser, which would need a security review.
- **A row that matches a line already Received or Disputed never changes it.** The row is shown as already recorded, with any difference flagged for the advisor to fix by hand. This is also what keeps §18.4's MFA step-up out of scope: the step-up is required for an import that AFFECTS received commissions, and this one cannot. **If an import is ever allowed to update a paid line, the step-up comes back with it.**
- **One statement row per booking.** A second row for a booking already matched in the same file is flagged as a duplicate, never summed.
- **An unmatched row can become a new line**: the advisor picks the trip, and reconciling creates the line already paid, filled in from the row.

**Nothing touches the ledger until "Mark as reconciled".** Upload, mapping and each decision change only these two tables. Reconcile then applies every decision in one transaction, with one `audit_event` per ledger line it pays or creates and one for the statement, through the same `commission_audit()` as Stage 2: if any audit row fails, nothing lands. Uploads and discards are audited too; mapping and the per-row decisions are not, because they change nothing outside the statement and reconcile's audit rows record the decision that took effect (the row and how it was matched).

**Reconcile re-checks every decision against the ledger as it is now, under lock.** Reconciles of one advisor take turns (an advisory lock), and every line a confirmed row pays is locked before anything is read. Then:
- a confirmed row whose line has since been **paid by hand** becomes already recorded, and the line keeps what the advisor recorded;
- a row whose line was **removed**, or whose new line's trip or supplier is gone, goes back to needing a decision;
- a confirmed row whose line now carries a **different reference** goes back to needing a decision (that line is another booking's);
- a row whose reference is **already on another line** (put there by hand, or by another statement reconciled first) is pointed at that line: already recorded if it is paid, otherwise a suggestion to confirm. Two statements each creating the same booking counted its money twice before this (found in review);
- a second row in the same statement paying or creating for the **same booking** is a duplicate again.

Any of these stops the reconcile with the rows that need the advisor at the top of the screen.

**What the matcher will not confirm on its own.** A reference shorter than four characters is not a key (it neither matches nor makes a duplicate). A supplier confirmation number whose row names a different supplier is only a suggestion: confirmation numbers are short and reused, and review found a $2 row from another supplier confirmed onto a $1,212 line. Amounts are capped at $99,999,999.99, the cap hand entry has. Both lookups are indexed on `commission_ref_key()` (a 1,000-row statement against a large book went from 18 seconds to under one).

**A discarded statement's file is deleted from the bucket**; its `document` row stays, archived, as the record that it existed.

### 10.3 CommissionImportRow

**Phase:** P1. Added 20261012120000: the Data Model had nowhere to keep an imported row that matched nothing, and screen 3.7.6 lists them.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | v7, minted by the Edge Function |
| `import_id` | `uuid` | No | Public | FK → CommissionImport |
| `row_number` | `integer` | No | Public | 1 = the first data row under the header. Unique per import |
| `cells` | `text[]` | No | PII | The row exactly as the file had it, aligned to `headers`. Statements carry traveler names |
| `reference` | `text` | Yes | Internal | The booking reference, per the column map |
| `supplier_text` | `text` | Yes | Internal | The supplier as the statement names it |
| `traveler_text` | `text` | Yes | PII | The traveler as the statement names it |
| `gross_cents` | `bigint` | Yes | Internal | — |
| `received_cents` | `bigint` | Yes | Internal | What Inteletravel paid on this row. Required for a row to be readable, and more than $0 |
| `fee_cents` | `bigint` | Yes | Internal | What the host agency kept, when the statement shows it |
| `paid_on` | `date` | Yes | Internal | The row's own date, or the statement date; never in the advisor's future |
| `currency` | `char(3)` | No | Internal | `USD` (BRD §2) |
| `parse_error` | `text` | Yes | Internal | Why the row could not be read, in words the screen shows |
| `state` | `commission_import_row_state` enum | No | Internal | See below |
| `match_basis` | `commission_match_basis` enum | No | Internal | How the line was found: `reference` (already on a line), `confirmation` (a booking's supplier confirmation number), `supplier_and_traveler` (supplier name, traveler last name and a close amount), `manual`, or `none` |
| `suggested_commission_id` | `uuid` | Yes | Public | FK → Commission. The matcher's pick, kept so "use the suggestion" survives a change of mind |
| `commission_id` | `uuid` | Yes | Public | FK → Commission. The line this row pays (`confirmed`), already paid (`already_recorded`), or created (`to_create`, once reconciled) |
| `new_trip_id` | `uuid` | Yes | Public | FK → Trip. For `to_create` |
| `new_supplier_id` | `uuid` | Yes | Public | FK → Supplier. For `to_create` |
| `new_gross_cents` | `bigint` | Yes | Internal | For `to_create` |
| `new_commission_pct` | `numeric(5,2)` | Yes | Internal | For `to_create` |
| `new_commission_id` | `uuid` | Yes | Public | The id the created line will take, minted when the advisor chose to create it |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**States.** `confirmed` (pays its line on reconcile; set by a `reference` or `confirmation` match, or by the advisor), `suggested` (a `supplier_and_traveler` match the advisor must confirm), `unmatched`, `duplicate` (a second row for a booking already matched in this file), `unreadable` (has a `parse_error`), `already_recorded` (its line is already paid; never changed), `to_create` and `ignored`. Reconcile refuses while any row is `suggested`, `unmatched`, `duplicate` or `unreadable`: every row is accounted for before money moves.

**Indexes:** unique `(import_id, row_number)`; **partial unique `(import_id, commission_id) WHERE state = 'confirmed'`**, so two rows can never both pay one line.

**What reconcile does to a confirmed row's line:** status `received`, or `disputed` when `expected − fee − received` is above zero; the row's amount, fee (0 when the statement has none) and paid-on date; the row's reference, when the line has none and no other line holds it; and `import_id`. A created line takes its trip, supplier, gross and rate from the advisor's choice, its terms from the supplier's defaults (`after_travel`, 0 days when the supplier has none), and its payment from the row.

---

## 11. Lead Domain

> **REVIVED 2026-10-21 IN A SMALLER SHAPE (P2). See BRD §6.5.** Gyasi's rule: anyone who asks
> for a quote is a client (a Trip in `inquiry`, unchanged since 2026-09-09); anyone who only
> sends a message without an account is a **lead**. The 2026-09-09 shape below was built for
> the other case, a quote request from somebody with no account, and is replaced rather than
> built: there are no search criteria on a message (`destinations`, dates, budget), no
> `qualified` stage, no `converted_to_trip_id` (a lead converts to a CLIENT, who then asks for
> trips), and no `LeadSource` table (the source is an enum on the lead, and campaign tags are
> three columns). `conversation.lead_id` (§12.1) is not built either: a lead has no thread,
> because the advisor replies from his own email app.
>
> Built by `20261031120000_leads.sql`. Every table here is service-role only; the advisor
> reads through SECURITY DEFINER functions keyed on `current_agent_id()`, as the rest of the
> agent read surface does, and writes through the `agent-lead` Edge Function. The public form
> writes through `lead-message` (anonymous, spam-checked).

### 11.1 Lead

**Phase:** P2 (built 2026-10-21)

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | Server default `uuid_v7()` |
| `agent_id` | `uuid` | No | Public | FK → Agent. The one active advisor, the same rule `handle_new_user()` uses for sign-ups (several active advisors is P3 routing) |
| `client_id` | `uuid` | Yes | Public | FK → Client. Set when the email was already a client's, when the advisor invites them, or when they sign up and confirm the same address |
| `email` | `citext` | No | PII | Required on the form |
| `first_name` | `text` | No | PII | Required on the form; 1 to 80 characters |
| `last_name` | `text` | Yes | PII | Optional; "Invite to an account" asks for it, because `client.last_name` is NOT NULL |
| `phone` | `text` | Yes | PII | Optional; up to 40 characters |
| `source` | `lead_source` enum | No | Internal | `website` (the form), `email`, `phone`, `referral`, `social`, `other` (the last five for "Add lead") |
| `status` | `lead_status` enum | No | Internal | `new`, `contacted`, `converted`, `closed` |
| `already_client` | `boolean` | No | Internal | True when the form's email was already on a client record: saved, linked, `converted` at once, labelled "Already a client", not counted as a new lead |
| `utm_source` / `utm_medium` / `utm_campaign` | `text` | Yes | Internal | From the first message's page URL, up to 100 characters each |
| `first_contacted_at` | `timestamptz` | Yes | Internal | "Mark contacted". Set once; reopening keeps it |
| `converted_at` | `timestamptz` | Yes | Internal | Set with `status = 'converted'` |
| `closed_at` | `timestamptz` | Yes | Internal | Set with `status = 'closed'`; cleared on reopen. The retention clock |
| `close_reason` | `lead_close_reason` enum | Yes | Internal | `not_a_fit`, `no_reply`, `went_elsewhere`, `other`. Never shown to the lead |
| `close_note` | `text` | Yes | Internal | Optional private note on close, up to 500 characters. Refused if it holds a card number (§18.1a), as `phone` is |
| `last_message_at` | `timestamptz` | No | Internal | The newest message; the list's order |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**Constraints:** `converted` ⇔ `converted_at` and `client_id` set; `closed` ⇔ `closed_at` and
`close_reason` set; `already_client` implies `converted`. **One open lead per email:** unique on
`(agent_id, email) WHERE status IN ('new', 'contacted')`, so a second message joins it and a
message after Converted or Closed starts a new lead.

**Linking to a client** (`lead_link_client()`): open leads with the client's email, for the
client's advisor, become `converted` with `client_id` set. It runs when a client row is
inserted (the advisor's "Create client", or a sign-up whose address is already confirmed, such
as Google) and when a sign-up's address is confirmed (a trigger that fires after
`handle_user_email_confirmed()`, so it links the record that adoption kept). It does NOT run
for a sign-up whose address is still unconfirmed: anybody can type somebody else's email into
a sign-up form.

**Retention:** a daily sweep deletes leads 24 months after `closed_at`, messages with them.
Converted leads are kept as part of the client's history. "Delete as spam" deletes at once.

### 11.2 LeadMessage

**Phase:** P2 (built 2026-10-21)

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | Server default `uuid_v7()` |
| `lead_id` | `uuid` | No | Public | FK → Lead, `ON DELETE CASCADE` |
| `body` | `text` | No | PII | 1 to 2,000 characters. What the visitor wrote, or what the advisor noted on "Add lead". **Refused if it holds a card number** (§18.1a's guard): the form says so and asks them to leave it out |
| `entered_by_agent` | `boolean` | No | Internal | True for "Add lead"'s note |
| `page` | `text` | Yes | Internal | Which public page the form was opened from: `landing`, `how-it-works`, `about`, `topic`, `results`, `detail`, `join` (the web's `InquirySource`), or `app` for the Android public screens |
| `about_kind` | `text` | Yes | Internal | `trip` or `topic`, when the visitor was viewing one |
| `about_slug` | `text` | Yes | Internal | Its catalog slug, up to 120 characters |
| `about_label` | `text` | Yes | Internal | What the form showed them ("About: a Caribbean week"), up to 120 characters. As the page sent it: shown to the advisor only |
| `created_at` | `timestamptz` | No | Public | — |

### 11.3 LeadSubmitThrottle

**Phase:** P2 (built 2026-10-21). The form's per-address limit: **five sends per hour** from one
network address. The address is never stored: `ip_hash` is SHA-256 of the address plus a
random salt that is made fresh each day (`lead_throttle_salt`) and deleted with the rows after a
day, so yesterday's hashes cannot be matched to anything.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `ip_hash` | `bytea` | No | Internal | — |
| `created_at` | `timestamptz` | No | Public | — |

`lead_throttle_salt (day date PRIMARY KEY, salt bytea NOT NULL)` holds the day's salt. Both
tables are service-role only and emptied of anything older than a day by the daily sweep.

The other two spam checks live in `lead-message` and store nothing: a hidden field only bots
fill, and a form sent less than three seconds after it was drawn. Both answer like a success,
so a bot learns nothing, and write nothing.

---

## 12. Communication Domain

### 12.1 Conversation

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `client_id` | `uuid` | No | Public | FK → Client |
| `agent_id` | `uuid` | No | Public | FK → Agent |
| `trip_id` | `uuid` | Yes | Public | FK → Trip (null for general/pre-trip threads) |
| `lead_id` | `uuid` | Yes | Public | **Not built (2026-10-21).** Was: FK → Lead when a conversation began as a lead. A lead has no thread: the advisor replies from his own email app, and an invited lead's conversations begin once they are a client (§11) |
| `subject` | `text` | Yes | PII | Optional |
| `last_message_at` | `timestamptz` | No | Public | For inbox sorting |
| `last_message_preview` | `text` | Yes | PII | Denormalized |
| `client_unread_count` | `integer` | No | Internal | — |
| `agent_unread_count` | `integer` | No | Internal | — |
| `archived_at` | `timestamptz` | Yes | Public | The thread is gone **for the client**: their read policy and `trip-message`'s find-or-create both skip it. Not the advisor's inbox archive, which is the next field |
| `agent_archived_at` | `timestamptz` | Yes | Internal | Since 20261015120000. Archived from the **advisor's** inbox (Screen 3.10.1): the `last_message_at` the advisor archived through. The thread counts as archived only while nothing client-visible has been written since (`agent_archived_at >= last_message_at`), so a client's next message brings it back. Archiving also sets `agent_unread_count` to 0. Withheld from the client grant |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**Indexes:** index on `(agent_id, last_message_at desc)`; index on `(client_id, last_message_at desc)`; index on `(trip_id)`. Since 20261015120000, **one live thread per trip and one live general thread per client**: unique on `(client_id, trip_id) WHERE archived_at IS NULL AND trip_id IS NOT NULL` and on `(client_id) WHERE archived_at IS NULL AND trip_id IS NULL`. Both writers find-or-create, and the client and the advisor could otherwise each create the same thread at the same moment.

> **Reclassified September 2026, when `trip_read_policies` shipped.**
> `client_unread_count` is granted to `authenticated`. It is the *client's own* unread count
> and Screen 2.2.3 renders it ("Messages · 2 unread"); marking it Internal alongside
> `agent_unread_count` reads like an artefact of the two being added as a pair.
> `agent_unread_count` stays Internal and excluded — how far behind the agent is on their
> inbox is not something a client should be able to poll.

> **Writers, since 20261015120000 (§3.10 Stage 1).** The client posts through `trip-message`
> (§2.2.7, §2.6). The advisor posts through the `agent-message` Edge Function and
> `agent_send_message`, which does the whole send in one transaction: find-or-create the
> thread, insert the message, and update this row. **An internal note touches nothing here a
> client can read**: `last_message_at` and `last_message_preview` are in the client grant, so
> only a client-visible reply moves them and raises `client_unread_count`.
>
> **Reading clears only what was on screen.** Sending, opening a thread
> (`agent_mark_conversation_read`) and the client's own open (`client_mark_conversation_read`,
> on web and mobile) each name the `created_at` of the newest message the screen showed, and
> the count drops to the messages newer than that, never rising. A message that lands while
> the page is open stays unread. Before §3.10 nothing raised or cleared `client_unread_count`.
>
> `trip-message`'s update of this row is one statement since 20261015120000
> (`conversation_record_client_message`): `agent_unread_count + 1` in SQL rather than a read
> and a write from TypeScript, which undid an advisor's clear that landed in between, and
> `last_message_at` only moves forward. A thread of an archived client or trip can still be
> answered; a NEW thread needs a live client and trip; a client merged into another drops out
> of the advisor's inbox.
>
> **Overdue (Screen 3.10.1's "past SLA"; Gyasi, 2026-10-13: one business day, Sundays never
> count).** A thread is awaiting a reply when its last client-visible message is the client's.
> It is due at the end of the next business day after the FIRST client message since the
> advisor's last reply, in the advisor's time zone, Monday to Saturday: a message on Saturday
> or Sunday is due at the end of Monday. Computed by `conversation_reply_due_at()`; nothing is
> stored.

### 12.2 Message

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `conversation_id` | `uuid` | No | Public | FK → Conversation |
| `sender_user_id` | `uuid` | No | Public | FK → User |
| `sender_role` | `user_role` enum | No | Public | Denormalized for fast filtering |
| `body` | `text` | No | PII | Plain or markdown. Refused if it holds a card number; an emailed reply has it masked before it is stored (§18.1a, with what that does not catch) |
| `is_internal_note` | `boolean` | No | Internal | If true, only agent sees |
| `is_auto_reply` | `boolean` | No | Public | §3.12.2 (PR 2). True for an out-of-office automatic reply (§12.12). Sent as the advisor (`sender_role = 'agent'`), shown tagged "Automatic reply" on both sides, granted to the client. Never counts as the advisor having answered: the reply-owed clock (`agent_threads_for_current_agent`) skips it |
| `read_by_other_at` | `timestamptz` | Yes | Internal | Read receipts |
| `channel` | `text` | No | Public | `app` or `email`; default `app`. Specified for §3.10 Stage 4 (not built): `email` marks a client reply that arrived by email (§12.10), so the thread can say "by email" |
| `emailed_at` | `timestamptz` | Yes | Internal | Specified for §3.10 Stage 4 (not built). Set by `email-dispatch` on every advisor reply an email carried, when the SMTP server accepts it; drives the advisor-only "Emailed" mark (§23). Withheld from the client grant |
| `created_at` | `timestamptz` | No | Public | — |
| `archived_at` | `timestamptz` | Yes | Public | — |

**Indexes:** index on `(conversation_id, created_at)`.

> **`is_internal_note` is enforced as a ROW filter, September 2026.** The client read
> policy tests `is_internal_note = false` in its `USING` clause, and the column is *also*
> excluded from the grant. Both are needed, and the order of reasoning matters: withholding
> the column does **not** hide the rows — a grant decides which columns come back, never
> which rows. Column-only protection would have delivered the agent's private notes to the
> client as ordinary messages, with the one field that identified them stripped off.
>
> `read_by_other_at` is excluded too: read receipts are named in Screen-Inventory §2.2.7 but
> nothing has decided their semantics, and shipping one silently makes a promise about the
> agent's attention that nobody agreed to.

### 12.3 MessageAttachment

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `message_id` | `uuid` | No | Public | FK → Message |
| `document_id` | `uuid` | No | Public | FK → Document |
| `created_at` | `timestamptz` | No | Public | Default `now()` |

**No `updated_at`, deliberately.** An attachment is a join row: it is created when a message
is sent and deleted if the message is, and there is no field on it a later write could change.
Every other table in this document carries both timestamps, so the absence is worth stating
rather than looking like an omission.

### 12.4 MessageTemplate

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `agent_id` | `uuid` | No | Public | FK → Agent (owner) |
| `category` | `text` | No | Internal | `lead_response`, `proposal`, `booking_confirmation`, `pre_trip`, `post_trip`, `payment_reminder`, `other`. CHECKed since §3.10 Stage 2 |
| `name` | `text` | No | Internal | 1 to 80 characters, trimmed (CHECKed since §3.10 Stage 2) |
| `subject` | `text` | Yes | Internal | Unused until email (§3.10 Stage 4); the editor does not show it |
| `body_markdown` | `text` | No | Internal | With `{{merge_fields}}` from the fixed set below. PLAIN TEXT until Stage 4 despite the name; at most 8,000 characters, one message's ceiling |
| `tags` | `text[]` | No | Internal | Free-form |
| `archived_at` | `timestamptz` | Yes | Public | The only delete (§20.1); Restore clears it |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | Shown on the library card as "Last edited" |

**Given a producer by §3.10 Stage 2 (settled 2026-10-14, Gyasi).** The table existed from the
initial migration with no write path and no rows. Writes go through the `agent-message-template`
Edge Function to service-role SQL, the way every agent write on this surface does; reads are a
definer accessor scoped by `current_agent_id()`. **No `audit_event` rows**: a template holds no
client data, so it is outside Rule 3's sensitive tables, and the messages it produces are
recorded the usual way.

**The merge fields are a fixed set**, checked on save (an unknown token is refused, named):

| Token | Filled from |
|---|---|
| `{{client.firstName}}` | `client.preferred_name`, else `first_name` |
| `{{trip.name}}` | `trip.title` |
| `{{trip.destination}}` | `trip.destinations`, joined "A", "A and B", "A, B and C" |
| `{{trip.dates}}` | `trip.start_date` / `end_date`, the app's date-range format |
| `{{agent.firstName}}` | the first word of `agent.display_name` |
| `{{payment.label}}` | `payment_milestone.label` |
| `{{payment.amount}}` | what is still owed on it: `amount_cents - paid_cents` |
| `{{payment.dueDate}}` | `payment_milestone.due_date` |
| `{{payment.link}}` | `payment_milestone.pay_url`, the full link as stored (added 2026-10-16, §9.5) |

The `payment.*` four fill only when the picker is opened from a milestone (Trip Detail's
"Remind the client", or §3.6.2 Send Payment Link). A field with no value is never filled with blank space: the picker turns
"Insert as-is" off and Send refuses while any token remains (Screen Inventory §3.10.3).

> **Amended 2026-10-16 — `{{payment.link}}` added.** It fills from the milestone's `pay_url`.
> A milestone with no link leaves the token unfilled and flagged as missing, exactly like any
> other token with no value, so a reminder can never go out with a blank where the link
> should be. The save-time check that refuses unknown tokens accepts this one from the same
> date. The payment reminder starter template should gain the token too; that is a template
> content change for whoever builds §3.6, and a template an advisor already edited is never
> rewritten.

**Nothing links a message to its template.** A message stores only its merged words, so
editing a template never changes one already sent, and there is no "used N times" count.

**Starter templates.** A migration gives every agent that exists when it runs the seven
starters (lead response, proposal, booking confirmation, pre-trip 14 day, pre-trip 7 day,
post-trip, payment reminder) through `seed_starter_message_templates(agent_id)`, which writes
nothing for an agent who already has a template. The local seed calls it for its advisor.
Copying them to an advisor created later waits for P3's multi-agent work.

### 12.5 NotificationPreference

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `user_id` | `uuid` | No | Public | PK; FK → User |
| `channels` | `jsonb` | No | Internal | Matrix: `{category: {email, push}}`. Agent categories (§3.12.3): `client_messages` (default push on, email off) and `quote_requests` (push on, email on; since 2026-10-21 it also covers a lead's message, and the switch reads "New inquiries and messages". The key keeps its name so saved settings carry over); a missing key means the default, NOT "on" (unlike a client's `messages`). No `sms`: there is no SMS provider |
| `quiet_hours_start` | `time` | Yes | Internal | — |
| `quiet_hours_end` | `time` | Yes | Internal | — |
| `updated_at` | `timestamptz` | No | Public | — |

> **For an agent, rest hours are the working hours** in `agent_availability.weekly_schedule`
> (§3.12.2, ruled 2026-10-17, applied in §3.12 PR 2), and out-of-office (§7.5) is rest too;
> `quiet_hours_*` is not used for agents. Until PR 2 lands, rest hours stay 9pm to 7am and all
> of Sunday (§3.10 Stage 3b, Gyasi 2026-10-15), which is exactly the working-hours default. Sunday is not a
> column: rest is not lateness, the same reason the overdue clock skips it (§3.10 Stage 1).
>
> **First writer, specified for §3.10 Stage 4 (2026-10-16, not built): the email opt-out.**
> A client's "Stop emailing me about messages" link sets `channels.messages.email = false`,
> creating the row if there is none (today no path creates one). Reading it: a missing row,
> category or channel means **on**; only an explicit `false` is off. The link turns off this
> one email only; push and in-app are untouched, and 2.5.6's full matrix reads the same row when
> it ships. The confirmation page offers "Turn them back on" through the same token. Rest hours
> for a client's email use this row's `quiet_hours_*` with the same 9pm to 7am and Sunday
> default, in the client's `platform_user.time_zone`.

### 12.6 PushDevice

**Phase:** P1 (§3.10 Stage 3b). One row per signed-in device that has turned notifications on.
Service-role only: no client or agent grant, never returned by an accessor. Written by the
`push-device` Edge Function (register on "Turn on", remove on sign-out) and pruned by the sender
when a push service reports the address gone. Security review: `docs/Push-Notifications-Security-Review.md`.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | v7, minted by the device |
| `platform_user_id` | `uuid` | No | Public | FK → PlatformUser. Advisors only in 3b |
| `platform` | `push_platform` enum | No | Internal | `android`, `web`, `ios` |
| `fcm_token` | `text` | Yes | Internal | Android (and iOS through APNs later: `apns_token`). Set iff `platform = 'android'` |
| `web_endpoint` | `text` | Yes | Internal | Web Push subscription URL. Set iff `platform = 'web'` |
| `web_p256dh` | `text` | Yes | Internal | The browser's public key for RFC 8291 |
| `web_auth` | `text` | Yes | Internal | The browser's auth secret for RFC 8291 |
| `label` | `text` | Yes | Internal | "Pixel 9 · Android", "Chrome · macOS", for a future device list |
| `created_at` | `timestamptz` | No | Public | — |
| `last_seen_at` | `timestamptz` | No | Public | Bumped on each register; a device unseen for 60 days is dropped |

Unique: `fcm_token` where not null, `web_endpoint` where not null (a token belongs to one
device, so re-registering moves it to the signed-in user rather than duplicating it).

### 12.7 PushOutbox

**Phase:** P1 (§3.10 Stage 3b). **One row per thread with something to tell the advisor**, so a
second message updates the row instead of queueing a second notification (ruling: one
notification per thread). Written by a trigger on `conversation.agent_unread_count` (rises: queue; reaches zero: clear),
so every path that records or reads a message drives it without being rewritten. Sent by the
`push-dispatch` Edge Function, which a one-minute `pg_cron` tick calls only when there is work.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | Server default `uuid_v7()`: no client ever writes a row |
| `agent_id` | `uuid` | No | Public | FK → Agent. Whose devices it goes to |
| `kind` | `text` | No | Public | §3.12.3 (PR 2): `message` (default) or `quote_request`; `lead_message` since 2026-10-21 (§11) |
| `conversation_id` | `uuid` | Yes | Public | FK → Conversation. Set iff `kind = 'message'`. Unique while `state = 'pending'` (a message during a send gets its own row) |
| `latest_message_id` | `uuid` | Yes | Public | FK → Message. The newest client message it is about. Set iff `kind = 'message'` |
| `trip_id` | `uuid` | Yes | Public | FK → Trip. The inquiry a quote request created. Set iff `kind = 'quote_request'` |
| `lead_id` | `uuid` | Yes | Public | FK → Lead, `ON DELETE CASCADE`. Set iff `kind = 'lead_message'`. Each message stands alone, like a quote request. Since 2026-10-21 |
| `hold_reason` | `text` | Yes | Public | `rest` or `away` when `held`: which words the summary uses ("while you rested" / "while you were away") |
| `message_count` | `integer` | No | Public | Client messages since the last notification |
| `due_at` | `timestamptz` | No | Public | Now, or the start of the advisor's next working period (§3.12.2: working hours ARE rest hours, and a day inside an out-of-office block is rest) |
| `held` | `boolean` | No | Public | True when it fell in rest hours: it joins the 7am SUMMARY instead of its own notification |
| `state` | `text` | No | Public | `pending`, `sending` (claimed by a dispatcher run), `sent`, `cleared` (read before it went), `failed` |
| `attempts` | `integer` | No | Public | Retries on a transient error, at most 3 |
| `claimed_at` | `timestamptz` | Yes | Public | When a run claimed it; a claim older than 5 minutes counts as a failed try and is retried |
| `sent_at` | `timestamptz` | Yes | Public | — |
| `needs_dismiss` | `boolean` | No | Public | Read after (or while) it was sent: a silent dismiss is owed to the phones, claimed once `sent` |
| `created_at` | `timestamptz` | No | Public | — |

**What a push carries:** on Android, only the thread id and a count (Google can read FCM
payloads; the app fetches the preview over its own session). On the web, the client's first
name, the trip and the first line (Web Push is end-to-end encrypted to the browser). The locked
screen shows the name only on the phone; on the web the system's own lock-screen setting
decides. **Never card data, never an internal note**, and a card number a client typed is masked
to its last four. An archived advisor is sent nothing. Finished rows are deleted after 30 days.

**Clearing:** reading a thread (either surface) marks its pending row `cleared`, and a sent one
owes a silent "dismiss" to the advisor's PHONES, so a notification read on the laptop disappears
on the phone. Browsers get no dismiss: a push that shows nothing is a policy problem there. A
dismiss is sent only while the thread is still read: if the client writes again first, the owed
dismiss is dropped (it would cancel the newer notification, which shares its tag), and the
dispatcher sends dismissals before new messages in each pass.

### 12.8 EmailOutbox

**Phase:** P1 (§3.10 Stage 4). **Specified 2026-10-16, not built.** One row per thread with an
advisor reply the client has not read yet, so a burst of replies goes as one email. The email
twin of §12.7: written by a trigger on `conversation.client_unread_count` (rises: queue or
extend; reaches zero: clear), so `agent_send_message` and every read path drive it unchanged.
Only a client-visible reply raises that count, so **an internal note can never be emailed**.
Sent by an `email-dispatch` Edge Function that the one-minute `pg_cron` tick calls only when a
row is due. Service-role only: no client or agent grant. Rulings and review:
`docs/Email-Provider-Review.md` §6.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | Server default `uuid_v7()`. Also the email's `Message-ID` local part: `<id@adventures.story-tail.com>` |
| `conversation_id` | `uuid` | No | Public | FK → Conversation. Unique while `state = 'pending'` |
| `client_user_id` | `uuid` | No | Public | FK → PlatformUser (role `client`). Whose verified account email it goes to |
| `first_message_at` | `timestamptz` | No | Public | `created_at` of the oldest reply this email carries; with the thread's newer replies it bounds what is sent |
| `latest_message_id` | `uuid` | No | Public | FK → Message. The newest reply it carries |
| `due_at` | `timestamptz` | No | Public | Newest reply + 5 minutes (each reply pushes it out, so a burst sends once), but never later than the first waiting reply + 30 minutes; then moved to 7am if it lands in the client's rest hours |
| `state` | `text` | No | Public | `pending`, `sending` (claimed), `sent`, `cleared` (read in the app first), `skipped` (see below), `failed` |
| `skip_reason` | `text` | Yes | Public | `opted_out`, `no_email`, `client_archived`. Set iff `state = 'skipped'` |
| `attempts` | `integer` | No | Public | Transient SMTP errors (4xx, timeouts) retry, at most 3; a 5xx fails at once |
| `claimed_at` | `timestamptz` | Yes | Public | A claim older than 5 minutes counts as a failed try and is retried |
| `sent_at` | `timestamptz` | Yes | Public | — |
| `last_error` | `text` | Yes | Internal | SMTP reply code and the server's text, **truncated to 200 characters and never holding the recipient or body** |
| `created_at` | `timestamptz` | No | Public | — |

**What is stored and what is not.** The row holds ids and times only. The dispatcher reads the
replies (`created_at >= first_message_at`, not internal notes, not archived) and the recipient
at send time, so a reply archived before the email goes is not sent, and no email body ever
sits in this table.

**Who gets an email.** Only a client who can sign in (a `platform_user` with role `client`),
sent to that account's **verified** email, never the advisor-typed `client.email`: an email
whose link needs a session and whose reply needs a sender is no use to someone with no account,
and an unverified address could be anyone's. A client with no account gets **no row at all**
(as push queues nothing for an advisor with no device); one whose email is missing or
unverified ends `skipped` with `no_email`. Skips are decided when the row falls due, so an
opt-out made in the five minutes is honoured. Settled
2026-10-16: such clients are skipped and the advisor is warned in the thread (§23).

**What an email carries:** the advisor's replies in order, card numbers masked to the last four
exactly as §12.7's notifications do, attachment **names only**, an "Open the conversation" link
to the thread (a plain link; it carries no token and signs no one in), a "Stop emailing me about
messages" link and RFC 8058 `List-Unsubscribe` / `List-Unsubscribe-Post` headers (§12.9), and
`Reply-To: info+<token>@adventures.story-tail.com`, the sending mailbox's own plus address (§12.9,
§12.10). Branded HTML with a plain-text part. From
"Gyasi at Story-Tail Adventures" at the app-only IONOS mailbox. `In-Reply-To` / `References` name
the thread's previous email so mail apps keep one conversation. **No open or click tracking.**
Finished rows are deleted after 30 days.

**Clearing:** the client reading the thread in the app before `due_at` marks the pending row
`cleared`, so a client who is already looking gets no email; reading PART of it moves
`first_message_at` past what they saw. There is no "un-send": once `sent`, reading changes
nothing.

**No reply is ever dropped (found in review, 2026-10-16).** A row that fails, goes stale or is
released while a newer row waits is `cleared`, and the waiting row's `first_message_at` moves back
to cover its replies. A run stops starting sends after 90 seconds and releases the rest
(`email_release`, no try counted); a `sending` row is only treated as stale after 15 minutes, so a
slow run is never re-claimed under itself. Delivery is at least once: a crash after IONOS accepts
but before the row is finished sends that email again.

### 12.9 EmailToken

**Phase:** P1 (§3.10 Stage 4). **Specified 2026-10-16, not built.** The secrets an email carries:
one **reply** token (in `Reply-To`) and one **unsubscribe** token (in the opt-out link and
header) per sent email. Service-role only. **Only a SHA-256 hash is stored**; the token itself
exists in the email and nowhere else, so a database read cannot forge a reply.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `token_hash` | `bytea` | No | Internal | PK. SHA-256 of the token: 128 random bits, lowercase base32 (26 characters, safe in an email local part) |
| `purpose` | `text` | No | Internal | `reply` or `unsubscribe` |
| `outbox_id` | `uuid` | Yes | Public | FK → EmailOutbox. Which email carried it; nulled when that row is retired after 30 days, since the token outlives it |
| `conversation_id` | `uuid` | No | Public | FK → Conversation. Where a reply lands |
| `client_user_id` | `uuid` | No | Public | FK → PlatformUser. Who may use it: a reply must come FROM this account's email; an unsubscribe turns off this user's email |
| `expires_at` | `timestamptz` | No | Public | Reply: sent + 1 year. Unsubscribe: sent + 2 years |
| `used_at` | `timestamptz` | Yes | Public | Last use; informational only (a reply token is reused by every reply to that email) |
| `created_at` | `timestamptz` | No | Public | — |

**A reply token dies early** when its thread is archived for the client
(`conversation.archived_at`), the client is merged into another, or the account is removed. An
expired row is deleted 30 days after `expires_at`. A token is per email rather than per thread,
so a leaked one exposes one email's reply path, never a whole conversation.

**The unsubscribe link and the one-click header** both post to an `email-unsubscribe` Edge
Function with the token; no sign-in, no confirmation step (RFC 8058 expects one click). It sets
§12.5's `channels.messages.email = false` and shows a page that says so, with "Turn them back
on". A GET only shows that page and changes nothing, so a mail scanner that follows links cannot
unsubscribe anyone.

### 12.10 InboundEmail

**Phase:** P1 (§3.10 Stage 4). **Built 2026-10-16, over IMAP** (Gyasi, 2026-10-16: replies are read
from the app's own mailbox, `info@adventures.story-tail.com`, not through Resend; library review
`docs/IMAP-Library-Security-Review.md`, imapflow 2.2.1). One row per message read from that
mailbox's INBOX, kept so a re-delivered message is handled once and so a rejection can be counted
without keeping the mail. Service-role only. Written by the `email-inbox` Edge Function, which
pg_cron's `email_inbox_tick()` calls every two minutes; it logs in with the sending login, records
each message, then moves it to `Processed`, `Rejected` or (unreadable) `Failed`; mail in those
folders is deleted after 30 days, since a reply may hold an unmasked card number. The sender verdict
counts only from the receiving server named by `EMAIL_AUTHSERV_ID`; see the review §3a.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | Server default `uuid_v7()` |
| `provider_email_id` | `text` | No | Internal | `mid:<Message-ID>` of the delivered message, or `imap:<UIDVALIDITY>:<UID>` when it has none. Unique: a re-delivery is a no-op (a re-delivered copy gets a new UID but keeps its Message-ID) |
| `outcome` | `text` | No | Public | `accepted`, `unknown_token`, `expired_token`, `sender_mismatch`, `thread_closed`, `empty`, `too_long`, `auto_reply` (an out-of-office or other automatic answer, by its RFC 3834 headers: never a client message) |
| `message_id` | `uuid` | Yes | Public | FK → Message. Set iff `accepted` |
| `files_dropped` | `integer` | No | Public | Attachments left off (Stage 4 keeps names only; none are fetched) |
| `received_at` | `timestamptz` | No | Public | — |

**Nothing about a rejected email is kept**: no From address, subject or body. Rows are deleted
after 90 days.

**Accepting a reply** needs every one of: a live `reply` token, found by the hash of the token in an
`info+<token>@` recipient or, when that was lost, as the reply token of OUR email named in the
reply's `In-Reply-To` / `References` (our Message-IDs are `<outbox-id@…>`; this works while the
outbox row exists, 30 days); a From header naming exactly one address, equal (case-insensitive) to that token's
account email, which must be verified, and the receiving server's DMARC (or SPF and DKIM) verdict
passing for it, read from the TOPMOST `Authentication-Results` only (a lower one came with the mail); a thread still open to the client. Then the new text
only (quoted history and signature stripped, no HTML rendered, card numbers masked to the last
four before anything is stored, at most 8,000 characters) becomes
a client message with `channel = 'email'`, written through the **same path as `trip-message`**
(`conversation_record_client_message`), so unread counts, push (§12.7), the overdue clock and
audit all behave as for an in-app message. **A rejected email gets no reply** (answering a
forged sender is backscatter). An accepted one with files gets one short automatic note, to the
verified sender only, saying files go in the app.

---

### 12.11 AgentAlertEmail

**Phase:** P1 (§3.12.3, PR 2). The advisor's own alert emails: one row per thing to tell them,
sent by `email-dispatch` alongside the client emails. Service-role only.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | Server default `uuid_v7()` |
| `agent_id` | `uuid` | No | Public | FK → Agent. Sent to `agent.email` (the sign-in email) |
| `kind` | `text` | No | Public | `client_message` or `quote_request`; `lead_message` since 2026-10-21 |
| `conversation_id` | `uuid` | Yes | Public | Set iff `client_message`. One pending row per thread: a second message adds nothing |
| `trip_id` | `uuid` | Yes | Public | Set iff `quote_request` |
| `lead_id` | `uuid` | Yes | Public | Set iff `lead_message`, `ON DELETE CASCADE`. Since 2026-10-21 |
| `state` | `text` | No | Public | `pending`, `sending`, `sent`, `cleared` (the thread was read first), `failed` |
| `attempts` | `integer` | No | Public | At most 3 |
| `claimed_at` / `sent_at` | `timestamptz` | Yes | Public | — |
| `last_error` | `text` | Yes | Internal | SMTP code and words, no address, 200 characters |
| `created_at` | `timestamptz` | No | Public | — |

**What it carries: never a client's words** (Q15). The client's name, the trip and an "Open in
Story-Tail" link to the thread or the inquiry trip, so client words (and any card number a
client types) stay out of the advisor's mail provider. A lead's alert (2026-10-21) is the same:
the lead's name and a link to the lead page, never what they wrote. **Due at once**: rest hours quiet push
only. Queued only when the advisor's `notification_preference` has that category's `email` on
(defaults: client messages off, quote requests on). Finished rows are deleted after 30 days.

### 12.12 AgentAutoReply

**Phase:** P1 (§3.12.2, PR 2). Which threads an out-of-office block has already answered, so
the automatic reply goes **once per thread per block**. Service-role only.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `time_off_id` | `uuid` | No | Public | FK → AgentTimeOff (§7.5), cascade. Half of the PK |
| `conversation_id` | `uuid` | No | Public | FK → Conversation, cascade. The other half |
| `message_id` | `uuid` | No | Public | FK → Message: the reply it sent (`is_auto_reply`) |
| `created_at` | `timestamptz` | No | Public | — |

Written by a trigger when a client message raises `conversation.agent_unread_count` while today
(advisor's zone) is inside a block with `auto_reply_enabled`. The reply's text is the block's
`auto_reply_text` with `{{return_date}}` filled ("Monday, July 8": the day after `ends_on`). It
raises `client_unread_count` (so the normal message email carries it) and leaves
`agent_unread_count` alone (it never marks the thread read).

---

## 13. Document Domain

### 13.1 Document

**Purpose:** Generic file blob — uploads, generated PDFs, receipts, photos. Stored in S3/R2 with a metadata row here. Used across the model: trip documents, travel documents, message attachments, commission CSV imports, receipts.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `owner_user_id` | `uuid` | No | Public | FK → User (uploader) |
| `client_id` | `uuid` | Yes | Public | FK → Client when scoped |
| `trip_id` | `uuid` | Yes | Public | FK → Trip when scoped |
| `kind` | `document_kind` enum | No | Internal | `passport`, `visa`, `insurance_cert`, `supplier_confirmation`, `receipt`, `photo`, `csv_import`, `pdf_proposal`, `pdf_itinerary`, `other` |
| `filename` | `text` | No | PII | — |
| `mime_type` | `text` | No | Internal | — |
| `size_bytes` | `bigint` | No | Internal | — |
| `storage_bucket` | `text` | No | Internal | — |
| `storage_key` | `text` | No | Internal | — |
| `checksum_sha256` | `bytea` | No | Internal | For dedup and integrity |
| `is_sensitive` | `boolean` | No | Internal | Triggers tighter access logging |
| `created_at` | `timestamptz` | No | Public | — |
| `archived_at` | `timestamptz` | Yes | Public | — |

**Indexes:** index on `(client_id)`; index on `(trip_id)`; index on `(checksum_sha256)` for dedup.

---

> **The client read policy uses a `kind` ALLOWLIST, September 2026.** This is the generic
> file table for the whole model — the purpose line above says so — and two of its tenants
> are agency-internal: `card_use_event.receipt_document_id` points here and
> `card_use_event.trip_id` is `NOT NULL`, so supplier-charge receipts are trip-scoped *by
> construction*, and `commission_import.document_id` points here too. A policy of "my
> client_id, or any of my trips" therefore hands the traveler the agency's economics through
> the side door, immediately after `cost_cents`, `total_commission_cents` and
> `proposal.snapshot` were all withheld to prevent exactly that.
>
> Client-readable kinds are `passport`, `visa`, `insurance_cert`, `supplier_confirmation`,
> `photo` and `pdf_itinerary`. It is an allowlist rather than a denylist so that a
> `document_kind` added later must be considered before it becomes client-readable.
>
> **`is_sensitive` is deliberately NOT part of the predicate.** It governs how a read is
> logged, not whether it is allowed; filtering on it would hide the client's own passport
> scan, which is the most obviously-theirs file in the table.
>
> `kind`, `mime_type` and `size_bytes` are granted despite their Internal markers — Screen
> 2.2.6 groups by kind, picks its PDF/IMG badge from mime_type and prints the size, and all
> three describe the client's own file. `storage_bucket`, `storage_key`, `checksum_sha256`
> and `is_sensitive` remain server-only.
>
> **Amended 2026-10-16.** `card_use_event` is dropped (§9.4), so the supplier-charge receipt
> example above no longer applies. The allowlist stays exactly as it is: `receipt` is still
> left out, and `commission_import.document_id` is still a live reason the policy must be an
> allowlist.

---

## 14. Search & Favorites Domain

### 14.1 SavedSearch

**Phase:** P2

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `user_id` | `uuid` | No | Public | FK → User |
| `name` | `text` | Yes | PII | Client-supplied label |
| `criteria` | `jsonb` | No | PII | Full search payload |
| `notify_on_match` | `boolean` | No | Internal | If true, agent gets alert on new matches |
| `created_at` | `timestamptz` | No | Public | — |
| `last_run_at` | `timestamptz` | Yes | Public | — |

### 14.2 Favorite

**Phase:** P2

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `user_id` | `uuid` | No | Public | FK → User |
| `entity_type` | `text` | No | Internal | `hotel`, `cruise`, `tour`, `destination` |
| `entity_key` | `text` | No | Internal | API-source-specific stable ID |
| `snapshot` | `jsonb` | No | Public | Cached display payload |
| `note` | `text` | Yes | PII | Client-supplied note |
| `created_at` | `timestamptz` | No | Public | — |

**Indexes:** unique on `(user_id, entity_type, entity_key)`.

---

## 15. System / Audit Domain

### 15.1 AuditEvent

**Purpose:** Append-only log of significant actions taken by users — especially agents acting on client data. The single most important table for security forensics, compliance reporting, and trust.

**Phase:** P1

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `actor_user_id` | `uuid` | Yes | Public | FK → User. Null for system events. |
| `actor_role` | `user_role` enum | Yes | Public | Denormalized |
| `event_type` | `text` | No | Internal | E.g., `client.updated`, `commission.received`, `payment_milestone.link_changed` (amended 2026-10-16: the old `card.revealed` example named an event that can no longer happen) |
| `target_entity` | `text` | Yes | Internal | E.g., `client`, `trip`, `payment_milestone` |
| `target_id` | `uuid` | Yes | Internal | The entity acted on |
| `metadata` | `jsonb` | No | Internal | Free-form structured detail |
| `ip_address` | `inet` | Yes | PII | — |
| `user_agent` | `text` | Yes | Internal | — |
| `created_at` | `timestamptz` | No | Public | — |

**Append-only.** Retained 7 years for tax/compliance; longer for card-related events.

> **Amended 2026-10-16.** No new card-related events can be written (§9 is retired), so the
> longer card retention covers nothing going forward. `payment_milestone.*` events (§9.5) keep
> the 7-year default.

**Indexes:** index on `(actor_user_id, created_at desc)`; index on `(target_entity, target_id, created_at desc)`; index on `(event_type, created_at desc)`.

### 15.2 Integration

**Phase:** P2

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | — |
| `provider` | `text` | No | Internal | `amadeus`, `hotelbeds`, `viator`, `widgety`, ... (`stripe` removed 2026-10-16: Stripe is not in the stack) |
| `environment` | `text` | No | Internal | `test`, `production` |
| `credentials_encrypted` | `bytea` | No | Tokenized | API key bundle, encrypted at rest |
| `config_payload` | `jsonb` | No | Internal | Provider-specific config |
| `enabled` | `boolean` | No | Internal | — |
| `last_health_check_at` | `timestamptz` | Yes | Internal | — |
| `last_health_status` | `text` | Yes | Internal | `ok`, `degraded`, `down` |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

### 15.3 FeatureFlag

**Phase:** P1 (optional, but cheap to include)

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `key` | `text` | No | Public | PK; e.g., `enable_self_guided_search` |
| `enabled` | `boolean` | No | Internal | — |
| `targeting` | `jsonb` | No | Internal | Per-role / per-user overrides |
| `description` | `text` | Yes | Internal | — |
| `updated_at` | `timestamptz` | No | Public | — |

---

## 16. Group Trip Domain (Phase 3)

> **Designed, not built.** Nothing in this section exists in a migration yet. It was
> settled with Gyasi on 2026-10-14 in a grilling session, and he has named it **the next
> feature after the P1 release**. The rulings it rests on, numbered 1 to 33, live in
> `design/briefs/group-trips.md`; the artboards are Screen Inventory §2.8.5 to §2.8.9 and
> §3.13 (proposed), mirrored in `design/source-prototype/pages/c28-group.html` and
> `a313-groups.html`. Rule numbers below ("rule 17") point into that brief.
>
> **This replaces the earlier §16 sketch.** That draft had two tables, `trip_group` and
> `group_member`, with one `coordinator_user_id`, a stored `total_pax`, and magic-link
> co-traveler access. The settled design needs co-leaders, a public sign-up page, agent-set
> options and a waitlist, so the sketch could not carry it. `total_pax` is gone on purpose:
> a headcount that is stored rather than counted is a sum with no producer, and it drifts
> the first time a party changes size.

### 16.0 How the pieces fit

- **A group owns one master trip.** The agent builds the shared itinerary on it once
  (rule 1). The master trip has no client and is never shown to one.
- **Every party is one `group_member` row, and gets its own Trip** once it holds a spot
  (rules 1 and 3). Deposits, documents and commission then run through the existing P1 flows
  on that Trip, untouched. (Amended 2026-10-16: "card authorizations" removed; a party's
  deposit is a payment milestone with a pay link, §9.5.)
- **Shared components stay linked.** A party's copy of a shared component points back at
  the master component, so an edit to the master can be pushed to every copy (rule 2).
- **Options are what people sign up for** (rules 6 to 10), and the agent marks each one
  public or hidden.
- **Leaders read through one function and nothing else** (rules 17 and 18). They get no
  table grants at all.

| Entity | Purpose |
|---|---|
| TripGroup | The group: name, dates, link, capacity, deadline, lifecycle |
| GroupLeader | A leader the agent assigned, before and after they claim an account |
| GroupOption | One thing a party can sign up for, with its price and deposit |
| GroupMember | One party: its option, status, size, place in line, and its Trip |
| GroupTraveler | One person in a party, by the name on their ID |
| GroupMemberFlag | A leader's note to the agent about one party |
| (columns on Trip and TripComponent) | The master trip marker and the master-component link |

### 16.1 TripGroup

**Purpose:** One group trip. Holds what the public page shows and what the agent controls.

**Phase:** P3 (next after the P1 release)

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public |  |
| `agent_id` | `uuid` | No | Public | FK → Agent |
| `name` | `text` | No | Public | "Grace Community Caribbean Cruise". Public because the page is |
| `slug` | `citext` | No | Public | Unique. Lowercase letters, digits and hyphens. The page lives at `story-tail.com/groups/<slug>` (rule 33) |
| `status` | `group_status` enum | No | Public | `draft`, `open`, `closed`, `departed`, `archived`. **"Full" is not stored** (see Notes) |
| `destination` | `text` | Yes | Public | Free text for the page header |
| `description` | `text` | Yes | Public | The agent's copy for the page |
| `hero_document_id` | `uuid` | Yes | Public | FK → Document (`photo`) |
| `start_date` | `date` | Yes | Public |  |
| `end_date` | `date` | Yes | Public |  |
| `cap_people` | `integer` | Yes | Internal | Headcount cap, counted in **people**, not parties (rule 11). NULL means no cap |
| `signup_deadline` | `timestamptz` | Yes | Public | NULL means no deadline |
| `waitlist_enabled` | `boolean` | No | Internal | Default `true` (rule 11) |
| `offer_window_hours` | `integer` | No | Internal | Default `72` (rule 12) |
| `invite_hold_days` | `integer` | No | Internal | Default `7` (rule 19) |
| `master_trip_id` | `uuid` | No | Internal | FK → Trip, unique. The shared itinerary (rule 1) |
| `featured_leader_id` | `uuid` | Yes | Internal | FK → GroupLeader. Whose welcome note leads the public page. NULL means the earliest claimed leader (§16.2, settled 2026-10-14) |
| `currency` | `char(3)` | No | Public | Always `USD` today |
| `opened_at` | `timestamptz` | Yes | Internal | Set on `draft → open` |
| `closed_at` | `timestamptz` | Yes | Internal |  |
| `departed_at` | `timestamptz` | Yes | Internal | Turns the leader roster read-only (rule 23) |
| `created_at` | `timestamptz` | No | Public |  |
| `updated_at` | `timestamptz` | No | Public |  |
| `archived_at` | `timestamptz` | Yes | Public | Ends leader access (rule 23) |
| `version` | `integer` | No | Internal | Optimistic concurrency |

**Notes:**
- **"Full" is derived.** The artboards show a Full status, but the group is full when the
  people holding spots reach `cap_people`, and that changes every time a party joins,
  shrinks or cancels. Storing it would need a trigger on every `group_member` write to keep
  it true. The read functions compute it instead: `status = 'open'` and the held headcount
  is at the cap.
- **Sign-ups are accepted only while** `status = 'open'`, the deadline has not passed, and
  the group is not full. A full group or option sends the visitor to the waitlist if
  `waitlist_enabled` (rule 13).
- **`draft` and `archived` groups have no public page.** The public function returns
  nothing for them, the same as for a slug that does not exist, so a draft cannot be found
  by guessing.

```sql
CREATE TYPE group_status AS ENUM ('draft','open','closed','departed','archived');

CREATE TABLE trip_group (
    id                  uuid PRIMARY KEY,
    agent_id            uuid NOT NULL REFERENCES agent(id),
    name                text NOT NULL,
    slug                citext NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    status              group_status NOT NULL DEFAULT 'draft',
    destination         text,
    description         text,
    hero_document_id    uuid REFERENCES document(id),
    start_date          date,
    end_date            date,
    cap_people          integer CHECK (cap_people IS NULL OR cap_people > 0),
    signup_deadline     timestamptz,
    waitlist_enabled    boolean NOT NULL DEFAULT true,
    offer_window_hours  integer NOT NULL DEFAULT 72 CHECK (offer_window_hours > 0),
    invite_hold_days    integer NOT NULL DEFAULT 7 CHECK (invite_hold_days > 0),
    master_trip_id      uuid NOT NULL UNIQUE REFERENCES trip(id),
    featured_leader_id  uuid,  -- FK → group_leader, added after that table exists (§16.2)
    currency            char(3) NOT NULL DEFAULT 'USD',
    opened_at           timestamptz,
    closed_at           timestamptz,
    departed_at         timestamptz,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    archived_at         timestamptz,
    version             integer NOT NULL DEFAULT 1,
    CHECK (end_date IS NULL OR start_date IS NULL OR end_date >= start_date)
);
CREATE INDEX trip_group_agent_status ON trip_group (agent_id, status);
```

```kotlin
@Serializable
data class TripGroup(
    val id: Uuid,
    val agentId: Uuid,
    val name: String,
    val slug: String,
    val status: GroupStatus,
    val destination: String? = null,
    val description: String? = null,
    val heroDocumentId: Uuid? = null,
    val startDate: LocalDate? = null,
    val endDate: LocalDate? = null,
    val capPeople: Int? = null,
    val signupDeadline: Instant? = null,
    val waitlistEnabled: Boolean = true,
    val offerWindowHours: Int = 72,
    val inviteHoldDays: Int = 7,
    val masterTripId: Uuid,
    val featuredLeaderId: Uuid? = null,
    val currency: String = "USD",
    val openedAt: Instant? = null,
    val closedAt: Instant? = null,
    val departedAt: Instant? = null,
    val createdAt: Instant,
    val updatedAt: Instant,
    val archivedAt: Instant? = null,
    val version: Int = 1
)

@Serializable enum class GroupStatus { DRAFT, OPEN, CLOSED, DEPARTED, ARCHIVED }
```

### 16.2 GroupLeader

**Purpose:** A leader the agent assigned to a group. A row exists from the moment the
agent adds the leader's email, before any account does (rule 15).

**Phase:** P3

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public |  |
| `group_id` | `uuid` | No | Public | FK → TripGroup |
| `user_id` | `uuid` | Yes | Public | FK → PlatformUser. NULL until the invite is claimed |
| `invite_email` | `citext` | No | PII | Where the claim invite went. Agent-only |
| `invite_token_hash` | `text` | Yes | Tokenized | Hash of the single-use claim token. Cleared on claim |
| `invited_at` | `timestamptz` | No | Internal |  |
| `claimed_at` | `timestamptz` | Yes | Internal | Until set, the page leaves out the note and photo (rule 15) |
| `is_traveling` | `boolean` | No | Internal | A leader does not have to travel (rule 14). A traveling leader also has a `group_member` row like anyone else (rule 16) |
| `welcome_note` | `text` | Yes | Public | Shown on the public page. Max 600 characters. The only page copy a leader can edit (rule 24) |
| `photo_document_id` | `uuid` | Yes | Public | FK → Document (`photo`) |
| `digest_enabled` | `boolean` | No | Internal | Daily sign-up email, default `false` (rule 22) |
| `created_at` | `timestamptz` | No | Public |  |
| `updated_at` | `timestamptz` | No | Public |  |
| `removed_at` | `timestamptz` | Yes | Internal | Soft removal by the agent. Access ends at once |

**Notes:**
- **Leaders are not a new `user_role`.** A leader is an ordinary `client` account that has
  a live `group_leader` row. Leadership is per group, so a role on the account would be
  wrong for every other group that person joins.
- **Whose note leads the public page** (settled 2026-10-14, §23). If
  `trip_group.featured_leader_id` is set and that leader is live and claimed, their note
  and photo lead. Otherwise the earliest `claimed_at` among live leaders wins, which covers
  the common one-leader group with nothing to set. The agent sets or clears it from the
  Leaders panel. Removing the featured leader does not need to clear the column: the read
  function skips a removed or unclaimed leader and falls back to the earliest claim.

```sql
CREATE TABLE group_leader (
    id                 uuid PRIMARY KEY,
    group_id           uuid NOT NULL REFERENCES trip_group(id),
    user_id            uuid REFERENCES platform_user(id),
    invite_email       citext NOT NULL,
    invite_token_hash  text,
    invited_at         timestamptz NOT NULL DEFAULT now(),
    claimed_at         timestamptz,
    is_traveling       boolean NOT NULL DEFAULT false,
    welcome_note       text CHECK (welcome_note IS NULL OR char_length(welcome_note) <= 600),
    photo_document_id  uuid REFERENCES document(id),
    digest_enabled     boolean NOT NULL DEFAULT false,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    removed_at         timestamptz,
    CHECK ((claimed_at IS NULL) = (user_id IS NULL))
);
CREATE UNIQUE INDEX group_leader_live_user  ON group_leader (group_id, user_id) WHERE removed_at IS NULL AND user_id IS NOT NULL;
CREATE UNIQUE INDEX group_leader_live_email ON group_leader (group_id, invite_email) WHERE removed_at IS NULL;

-- trip_group is created first, so its featured-leader FK is added here.
-- The composite key stops a group from featuring another group's leader.
ALTER TABLE group_leader ADD CONSTRAINT group_leader_id_group UNIQUE (id, group_id);
ALTER TABLE trip_group ADD CONSTRAINT trip_group_featured_leader
    FOREIGN KEY (featured_leader_id, id) REFERENCES group_leader (id, group_id);
```

```kotlin
@Serializable
data class GroupLeader(
    val id: Uuid,
    val groupId: Uuid,
    val userId: Uuid? = null,
    val inviteEmail: String,          // agent-only; never in a leader- or member-facing DTO
    val invitedAt: Instant,
    val claimedAt: Instant? = null,
    val isTraveling: Boolean = false,
    val welcomeNote: String? = null,
    val photoDocumentId: Uuid? = null,
    val digestEnabled: Boolean = false,
    val createdAt: Instant,
    val updatedAt: Instant,
    val removedAt: Instant? = null
)
```

### 16.3 GroupOption

**Purpose:** One thing a party can sign up for: a cabin type, a land package, day-trip
only, a cabin plus airfare (rule 6).

**Phase:** P3

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public |  |
| `group_id` | `uuid` | No | Public | FK → TripGroup |
| `name` | `text` | No | Public | "Balcony" |
| `description` | `text` | Yes | Public |  |
| `price_per_person_cents` | `bigint` | No | Public | Fixed, agent-entered (rule 7). Not a live supplier rate |
| `deposit_per_person_cents` | `bigint` | No | Public |  |
| `currency` | `char(3)` | No | Public | Matches the group |
| `max_occupancy` | `integer` | No | Public | People per unit ("sleeps up to 4") |
| `unit_limit` | `integer` | Yes | Internal | How many **units** (cabins, packages) the agent holds. Counted in parties, because one party takes one unit. NULL means no limit (rule 10) |
| `is_public` | `boolean` | No | Internal | Visitors and leaders see only public options (rule 8) |
| `order_index` | `integer` | No | Public | Display order |
| `created_at` | `timestamptz` | No | Public |  |
| `updated_at` | `timestamptz` | No | Public |  |
| `archived_at` | `timestamptz` | Yes | Public | An option with parties on it is archived, never deleted |

**Notes:**
- **A hidden option's name never reaches a leader.** The leader read model prints
  "Arranged by Gyasi" in its place (rule 30). The agent's name is read from the group's
  agent row, not hard-coded.
- **The two capacities count different things on purpose.** `trip_group.cap_people` counts
  heads, because the ship and the venue fill by headcount. `unit_limit` counts parties,
  because the agent holds eight cabins, not sixteen people.

```sql
CREATE TABLE group_option (
    id                        uuid PRIMARY KEY,
    group_id                  uuid NOT NULL REFERENCES trip_group(id),
    name                      text NOT NULL,
    description               text,
    price_per_person_cents    bigint NOT NULL CHECK (price_per_person_cents >= 0),
    deposit_per_person_cents  bigint NOT NULL CHECK (deposit_per_person_cents >= 0),
    currency                  char(3) NOT NULL DEFAULT 'USD',
    max_occupancy             integer NOT NULL CHECK (max_occupancy > 0),
    unit_limit                integer CHECK (unit_limit IS NULL OR unit_limit > 0),
    is_public                 boolean NOT NULL DEFAULT true,
    order_index               integer NOT NULL DEFAULT 0,
    created_at                timestamptz NOT NULL DEFAULT now(),
    updated_at                timestamptz NOT NULL DEFAULT now(),
    archived_at               timestamptz,
    CHECK (deposit_per_person_cents <= price_per_person_cents)
);
CREATE INDEX group_option_group_order ON group_option (group_id, order_index);
```

```kotlin
@Serializable
data class GroupOption(
    val id: Uuid,
    val groupId: Uuid,
    val name: String,
    val description: String? = null,
    val pricePerPersonCents: Long,
    val depositPerPersonCents: Long,
    val currency: String = "USD",
    val maxOccupancy: Int,
    val unitLimit: Int? = null,
    val isPublic: Boolean = true,
    val orderIndex: Int = 0,
    val createdAt: Instant,
    val updatedAt: Instant,
    val archivedAt: Instant? = null
)
```

### 16.4 GroupMember (one party)

**Purpose:** One party in a group: who owns it, which option it chose, how many people,
and where it stands. This replaces the old one-row-per-person `group_member`.

**Phase:** P3

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public |  |
| `group_id` | `uuid` | No | Public | FK → TripGroup |
| `option_id` | `uuid` | No | Public | FK → GroupOption. For a waitlisted party, the option it is waiting for (rule 10) |
| `client_id` | `uuid` | Yes | Public | FK → Client, the party owner. NULL only while `invited` and not yet claimed |
| `trip_id` | `uuid` | Yes | Public | FK → Trip, unique. Set when the party first **holds a spot** (see Notes) |
| `status` | `group_member_status` enum | No | Public | See the lifecycle below |
| `source` | `group_member_source` enum | No | Internal | `public_page`, `leader`, `agent` |
| `party_size` | `integer` | No | Public | People in the party. What capacity counts |
| `invite_email` | `citext` | Yes | PII | Only for a leader-added or agent-added party before it is claimed. Agent-only, **never shown to the leader who typed it** (rule 18) |
| `invite_token_hash` | `text` | Yes | Tokenized | Single-use claim token, cleared on claim |
| `invited_by_leader_id` | `uuid` | Yes | Internal | FK → GroupLeader, for "Added by Marcus Webb" |
| `hold_expires_at` | `timestamptz` | Yes | Internal | When an unclaimed invite releases its spots (rule 19) |
| `waitlist_position` | `integer` | Yes | Internal | Set only while `waitlisted` or `offered`. Lower goes first |
| `offer_expires_at` | `timestamptz` | Yes | Internal | Set only while `offered` (rule 12) |
| `signed_up_at` | `timestamptz` | No | Public | Shown to the leader as "Signed up" |
| `confirmed_at` | `timestamptz` | Yes | Internal |  |
| `cancelled_at` | `timestamptz` | Yes | Internal |  |
| `created_at` | `timestamptz` | No | Public |  |
| `updated_at` | `timestamptz` | No | Public |  |
| `version` | `integer` | No | Internal | Optimistic concurrency |

**Lifecycle (`group_member_status`):**

| Status | Holds spots? | Has a Trip? | How it gets here |
|---|---|---|---|
| `invited` | Yes, until `hold_expires_at` | No | A leader or the agent added the party (rule 19) |
| `requested` | Yes | Yes, in `inquiry` | Signed up on the page, or claimed an invite (rule 4) |
| `confirmed` | Yes | Yes | The agent confirmed the spot |
| `waitlisted` | No | No | Signed up while the group or option was full (rule 11) |
| `offered` | Yes, until `offer_expires_at` | No | A spot opened and the agent's offer went out (rule 12) |
| `declined` | No | No | Turned the offer down ("take me off the list") |
| `expired` | No | No | An invite ran out of time. **An offer that runs out does not land here** (see Notes) |
| `cancelled` | No | Kept, `cancelled` | Only the party or the agent can cancel (rules 20 and 26) |

**Notes:**
- **A party gets a Trip when it first holds a spot it has accepted,** which is `requested`.
  A waitlisted party has nothing to book yet, and a Trip in `inquiry` for every hopeful
  would flood the agent's worklist. An `offered` party that says yes moves to `requested`
  and gets its Trip then. An unclaimed invite has no client yet, and Trip needs one.
- **Deposit received and paid in full are not statuses.** They are read off the party
  Trip's `payment_milestone` rows: a paid `deposit` milestone, then every milestone paid
  or waived. Storing them here would be a second copy of §9.5 that nothing keeps in step.
  The leader read model derives them (rule 17).
- **Held headcount** is the sum of `party_size` over `invited`, `requested`, `confirmed`
  and `offered`. **Units used** on an option is the count of those same rows. Both are
  computed, never stored.
- **An offer that runs out sends the party to the back of the line** (settled 2026-10-14,
  §23). The party goes from `offered` back to `waitlisted`, `offer_expires_at` is cleared,
  and `waitlist_position` becomes one past the last position on that option's line. The
  party owner gets a short note saying so, with a way to leave the list. Keeping its old
  place would hand the next offer straight back to a party that did not answer, and stall
  the line by another full offer window each time. The agent can still move it up by hand.
- **Who can cancel** is enforced in the Edge Function, not here: the party owner or the
  agent. A leader can only flag (rule 20, §16.6).
- **Changing a party's option** is agent-only (rule 32). It rewrites `option_id` and the
  party Trip's price and milestones in one audited call.

```sql
CREATE TYPE group_member_status AS ENUM
  ('invited','requested','confirmed','waitlisted','offered','declined','expired','cancelled');
CREATE TYPE group_member_source AS ENUM ('public_page','leader','agent');

CREATE TABLE group_member (
    id                    uuid PRIMARY KEY,
    group_id              uuid NOT NULL REFERENCES trip_group(id),
    option_id             uuid NOT NULL REFERENCES group_option(id),
    client_id             uuid REFERENCES client(id),
    trip_id               uuid UNIQUE REFERENCES trip(id),
    status                group_member_status NOT NULL,
    source                group_member_source NOT NULL,
    party_size            integer NOT NULL CHECK (party_size > 0),
    invite_email          citext,
    invite_token_hash     text,
    invited_by_leader_id  uuid REFERENCES group_leader(id),
    hold_expires_at       timestamptz,
    waitlist_position     integer,
    offer_expires_at      timestamptz,
    signed_up_at          timestamptz NOT NULL DEFAULT now(),
    confirmed_at          timestamptz,
    cancelled_at          timestamptz,
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now(),
    version               integer NOT NULL DEFAULT 1,
    CHECK (client_id IS NOT NULL OR status IN ('invited','expired','cancelled')),
    CHECK (status <> 'offered' OR offer_expires_at IS NOT NULL),
    CHECK ((status IN ('waitlisted','offered')) = (waitlist_position IS NOT NULL)),
    CHECK (status <> 'invited' OR hold_expires_at IS NOT NULL)
);
-- Rule 5: one active party per account per group.
CREATE UNIQUE INDEX group_member_one_active_party ON group_member (group_id, client_id)
    WHERE client_id IS NOT NULL AND status NOT IN ('declined','expired','cancelled');
CREATE INDEX group_member_group_status ON group_member (group_id, status);
CREATE INDEX group_member_waitlist     ON group_member (group_id, option_id, waitlist_position)
    WHERE waitlist_position IS NOT NULL;
CREATE INDEX group_member_timers       ON group_member (hold_expires_at, offer_expires_at)
    WHERE status IN ('invited','offered');
```

```kotlin
@Serializable
data class GroupMember(
    val id: Uuid,
    val groupId: Uuid,
    val optionId: Uuid,
    val clientId: Uuid? = null,
    val tripId: Uuid? = null,
    val status: GroupMemberStatus,
    val source: GroupMemberSource,
    val partySize: Int,
    val invitedByLeaderId: Uuid? = null,
    val holdExpiresAt: Instant? = null,
    val waitlistPosition: Int? = null,
    val offerExpiresAt: Instant? = null,
    val signedUpAt: Instant,
    val confirmedAt: Instant? = null,
    val cancelledAt: Instant? = null,
    val createdAt: Instant,
    val updatedAt: Instant,
    val version: Int = 1
    // invite_email and invite_token_hash are server-only and have no field here (§21.2)
)

@Serializable enum class GroupMemberStatus { INVITED, REQUESTED, CONFIRMED, WAITLISTED, OFFERED, DECLINED, EXPIRED, CANCELLED }
@Serializable enum class GroupMemberSource { PUBLIC_PAGE, LEADER, AGENT }
```

### 16.5 GroupTraveler

**Purpose:** One person in a party, as the sign-up form collects them: the full name on
their ID, and adult or child (brief §2.5, settled in grilling round 3).

**Phase:** P3

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public |  |
| `member_id` | `uuid` | No | Public | FK → GroupMember |
| `full_name` | `text` | No | PII | As it appears on their ID. **The leader sees it** (rule 17, "names of the people in the party") |
| `age_band` | `traveler_age_band` enum | No | PII | `adult`, `child`. Not a birth date: birth dates are collected later, privately, through §6.4 |
| `is_owner` | `boolean` | No | Internal | True for the person who signed up |
| `companion_id` | `uuid` | Yes | PII | FK → Companion, when the owner later links this person to a saved companion |
| `order_index` | `integer` | No | Public |  |
| `created_at` | `timestamptz` | No | Public |  |
| `updated_at` | `timestamptz` | No | Public |  |

**Notes:**
- **This table exists because nothing else holds a trip's travelers by name.** Trip has
  `traveler_count` and a `traveler_breakdown` jsonb, and Companion is per client, not per
  trip.
- **It hangs off the party, not the trip, on purpose** (settled 2026-10-14, §23). A
  waitlisted party typed its names into the sign-up form but has no Trip yet, so a
  trip-keyed table has nowhere to put them. That also rules out the earlier idea of making
  this a view over a general `trip_traveler`. No `trip_traveler` is built now. If ordinary
  trips later need named travelers, build it then, and copy a party's names into it when
  the party gets its Trip.
- **A party's traveler rows can be fewer than `party_size`** while it is `invited`, because
  a leader enters a count, not names. The agent cannot move a party to `confirmed` until the
  counts match.

```sql
CREATE TYPE traveler_age_band AS ENUM ('adult','child');

CREATE TABLE group_traveler (
    id            uuid PRIMARY KEY,
    member_id     uuid NOT NULL REFERENCES group_member(id),
    full_name     text NOT NULL,
    age_band      traveler_age_band NOT NULL,
    is_owner      boolean NOT NULL DEFAULT false,
    companion_id  uuid REFERENCES companion(id),
    order_index   integer NOT NULL DEFAULT 0,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX group_traveler_one_owner ON group_traveler (member_id) WHERE is_owner;
```

```kotlin
@Serializable
data class GroupTraveler(
    val id: Uuid,
    val memberId: Uuid,
    val fullName: String,
    val ageBand: TravelerAgeBand,
    val isOwner: Boolean = false,
    val companionId: Uuid? = null,
    val orderIndex: Int = 0,
    val createdAt: Instant,
    val updatedAt: Instant
)

@Serializable enum class TravelerAgeBand { ADULT, CHILD }
```

### 16.6 GroupMemberFlag

**Purpose:** A leader's note to the agent about one party: "Ana says they can't make it in
March after all." This is how a leader asks for a cancellation without being able to
cancel (rule 20).

**Phase:** P3

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public |  |
| `member_id` | `uuid` | No | Public | FK → GroupMember |
| `leader_id` | `uuid` | No | Public | FK → GroupLeader |
| `note` | `text` | No | PII | Only the agent reads it. The leader sees only that a flag is open |
| `created_at` | `timestamptz` | No | Public |  |
| `resolved_at` | `timestamptz` | Yes | Internal |  |
| `resolved_by_agent_id` | `uuid` | Yes | Internal | FK → Agent |

```sql
CREATE TABLE group_member_flag (
    id                    uuid PRIMARY KEY,
    member_id             uuid NOT NULL REFERENCES group_member(id),
    leader_id             uuid NOT NULL REFERENCES group_leader(id),
    note                  text NOT NULL CHECK (char_length(note) BETWEEN 1 AND 1000),
    created_at            timestamptz NOT NULL DEFAULT now(),
    resolved_at           timestamptz,
    resolved_by_agent_id  uuid REFERENCES agent(id),
    CHECK ((resolved_at IS NULL) = (resolved_by_agent_id IS NULL))
);
CREATE INDEX group_member_flag_open ON group_member_flag (member_id) WHERE resolved_at IS NULL;
```

```kotlin
@Serializable
data class GroupMemberFlag(
    val id: Uuid,
    val memberId: Uuid,
    val leaderId: Uuid,
    val note: String,                 // agent-facing only
    val createdAt: Instant,
    val resolvedAt: Instant? = null,
    val resolvedByAgentId: Uuid? = null
)
```

### 16.7 Changes to Trip and TripComponent

**Trip.** Three changes, all new columns or relaxed constraints, so no existing row moves:

| Field | Change | Notes |
|---|---|---|
| `group_id` | **Add for real** | Listed in §8.2 since the first draft, but the initial migration (`20260514120000`) left it commented out. FK → TripGroup |
| `is_group_master` | **Add**, `boolean NOT NULL DEFAULT false` | True only for a group's master trip |
| `client_id` | **Relax to nullable**, with `CHECK (client_id IS NOT NULL OR is_group_master)` | A master trip belongs to no client (rule 1) |

**The master is a Trip, not a TripTemplate** (settled 2026-10-14, §23). Rule 2 needs edits
to reach every party, and a template cannot do that: trips are not linked back to the
template they came from, and §8.6 makes a template's payload read-only. The exclusion work
below is the price, paid knowingly.

Every client-facing policy on Trip keys on `client_id`, so a master trip is invisible to
clients by construction. **Every agent-side aggregate must exclude it**: the worklist, the
pipeline, commission forecasts and reports all read Trip, and a master trip with a cruise
on it would otherwise count as one more booking. Add `AND NOT is_group_master` to each, and
a test per surface that seeds a master trip and checks the totals do not move.

**TripComponent.** One new column:

| Field | Change | Notes |
|---|---|---|
| `master_component_id` | **Add**, `uuid REFERENCES trip_component(id)` | On a party's copy, the master component it came from. NULL on the master itself and on anything added to one party only (rule 2, "This party only") |

An edit to a master component is pushed by one Edge Function that updates every row whose
`master_component_id` points at it, bumps each party Trip's `version`, and writes one
`audit_event` per party Trip plus a notice to the party owner.

```sql
ALTER TABLE trip ADD COLUMN group_id uuid REFERENCES trip_group(id);
ALTER TABLE trip ADD COLUMN is_group_master boolean NOT NULL DEFAULT false;
ALTER TABLE trip ALTER COLUMN client_id DROP NOT NULL;
ALTER TABLE trip ADD CONSTRAINT trip_client_or_master CHECK (client_id IS NOT NULL OR is_group_master);
CREATE INDEX trip_group_id ON trip (group_id) WHERE group_id IS NOT NULL;

ALTER TABLE trip_component ADD COLUMN master_component_id uuid REFERENCES trip_component(id);
CREATE INDEX trip_component_master ON trip_component (master_component_id) WHERE master_component_id IS NOT NULL;
```

### 16.8 Read models and access

Nobody but the agent reads these tables directly. Three SECURITY DEFINER functions are the
only doors, each with an explicit column list, the same shape as §3.2's agent read surface.
**The leader rule is about columns, not rows,** so RLS alone cannot express it: a policy
can let a leader see a party's row, but not half of that row.

| Function | Caller | Returns | Never returns |
|---|---|---|---|
| `group_public_page(slug)` | `anon`, `authenticated` | Group name, dates, destination, description, hero, public options with a Full flag, day-level itinerary from the master trip, deadline, spots left **only when 10 or fewer** (rule 28), the featured leader's name, note and photo (or the earliest claimed leader's, §16.2), the agent's contact card, and the caller's own party if signed in (rule 5) | Hidden options, any party, headcount above 10, any email |
| `group_leader_roster(group_id)` | a live, claimed leader of that group | Per party: traveler names, `party_size`, option name or "Arranged by Gyasi", `signed_up_at`, status with the derived payment milestone, whether a flag is open, and "Added by" with the hold time. The waitlist: position, names, size, option. Status counts | Email, phone, address, birth dates, documents, dietary or accessibility notes, card data, **any amount**, commission, flag text (rule 18) |
| `group_member_card(group_id)` | the owner of an active party in that group | Group name, leader name and photo, "32 of 40 spots filled", and the caller's own waitlist position or offer deadline | Any other party (rule 25) |

**Writes all go through Edge Functions,** each of which writes an `audit_event`
(CLAUDE.md rule 3): sign up, join waitlist, accept or decline an offer, leader add-party,
leader invite-again (rule 31, a new 7-day hold), leader flag, leader note and photo, agent
confirm, agent cancel, agent change option (rule 32), agent reorder or skip the waitlist,
agent send offer, and the master-component push.

**The roster export** (rule 32) is an agent-only Edge Function. It carries contact details
and amounts, so it is never offered through the leader surface.

**Timers.** A pg_cron tick moves `invited` past `hold_expires_at` to `expired`, and
`offered` past `offer_expires_at` back to `waitlisted` at the end of that option's line
(§16.4), then offers the freed spot to the next `waitlisted` party on the same option. That
is never the party whose offer just ran out: if it is the only one waiting, the spot stays
open and the agent decides. Each move is audited. Nobody is moved into a spot without
accepting it (rule 12).

**Sign-up abuse.** The public sign-up function takes anonymous traffic and creates an
account, so it needs rate limiting and bot protection before launch. It must also answer a
duplicate email with the same response as a new one, so the page does not reveal who has
already signed up.

---

## 17. Enums & Lookup Values

Consolidated enum reference. Each enum is defined as a Postgres `CREATE TYPE` and mirrored as a Kotlin `enum class` in the shared module.

| Enum | Values | Used By |
|---|---|---|
| `user_role` | `client`, `agent`, `admin` | User, AuditEvent, Message |
| `auth_provider` | `email`, `google`, `apple` (unused since 2026-12-23, kept because Postgres cannot drop an enum value cheaply) | Account |
| `mfa_kind` | `totp`, `sms`, `backup_codes` | MfaDevice |
| `auth_event_type` | `login_attempt`, `login_success`, `login_failure`, `password_reset_request`, `password_reset_complete`, `mfa_challenge_issued`, `mfa_challenge_success`, `mfa_challenge_failure`, `account_locked`, `account_unlocked`, `session_revoked` | AuthEvent |
| `client_status` | `active`, `archived`, `merged_into` | Client |
| `agent_status` | `active`, `inactive`, `archived` | Agent |
| `travel_doc_kind` | `passport`, `visa`, `drivers_license`, `nexus`, `globalentry`, `insurance`, `vaccination`, `other` | TravelDocument |
| `supplier_kind` | `airline`, `hotel_brand`, `resort`, `cruise_line`, `tour_operator`, `insurance`, `transfer`, `other` | Supplier |
| `supplier_payment_kind` | `api`, `portal`, `unknown` | Supplier. **Deferred, no producer (2026-10-16)**: drives nothing now that Stripe is gone (§8.1) |
| `trip_type` | `cruise`, `all_inclusive`, `multi_destination`, `group`, `custom` | Trip, TripTemplate |
| `trip_status` | `inquiry`, `proposal`, `booked`, `in_progress`, `completed`, `cancelled` | Trip |
| `component_kind` | `flight`, `hotel`, `cruise`, `transfer`, `excursion`, `insurance`, `custom` | TripComponent |
| `block_kind` | `morning`, `afternoon`, `evening`, `all_day` | ItineraryActivity |
| ~~`card_status`~~ | `active`, `revoked`, `expired`, `failed` | **Retired 2026-10-16**, dropped with PaymentCard (§9.1) |
| ~~`card_auth_status`~~ | `active`, `revoked`, `expired`, `exhausted` | **Retired 2026-10-16**, dropped with CardAuthorization (§9.2) |
| ~~`auth_request_status`~~ | `pending`, `completed`, `expired`, `cancelled` | **Retired 2026-10-16**, dropped with AuthorizationRequest (§9.3) |
| `commission_status` | `expected`, `invoiced`, `received`, `disputed`, `lost` | Commission |
| `commission_payment_terms` | `at_booking`, `after_travel` | Commission, Supplier |
| `commission_import_status` | `mapping`, `review`, `reconciled`, `discarded` | CommissionImport |
| `commission_import_row_state` | `confirmed`, `suggested`, `unmatched`, `duplicate`, `unreadable`, `already_recorded`, `to_create`, `ignored` | CommissionImportRow |
| `commission_match_basis` | `reference`, `confirmation`, `supplier_and_traveler`, `manual`, `none` | CommissionImportRow |
| `lead_status` | `new`, `contacted`, `converted`, `closed` (2026-10-21; was `new`, `contacted`, `qualified`, `converted`, `lost`) | Lead |
| `lead_source` | `website`, `email`, `phone`, `referral`, `social`, `other` (2026-10-21; replaces `lead_source_kind` and the LeadSource table) | Lead |
| `lead_close_reason` | `not_a_fit`, `no_reply`, `went_elsewhere`, `other` | Lead |
| `document_kind` | `passport`, `visa`, `insurance_cert`, `supplier_confirmation`, `receipt`, `photo`, `csv_import`, `pdf_proposal`, `pdf_itinerary`, `other` | Document |
| `payment_milestone_kind` | `deposit`, `interim`, `final` | PaymentMilestone |
| `payment_milestone_status` | `scheduled`, `paid`, `waived`, `overdue` | PaymentMilestone |
| `testimonial_status` | `draft`, `submitted`, `approved`, `published`, `declined` | Testimonial |
| `cruise_sync_endpoint` | `cruise_lines`, `filter_options`, `coverage`, `ships`, `ports`, `cruises`, `cruise_detail` | CruiseSyncScope, CruiseApiRequest |
| `cruise_sync_status` | `running`, `ok`, `partial`, `skipped`, `failed` | CruiseSyncRun, CruiseSyncScope |
| `cruise_sync_trigger` | `cron`, `manual` | CruiseSyncRun |
| `group_status` | `draft`, `open`, `closed`, `departed`, `archived` | TripGroup (P3). "Full" is derived, not stored |
| `group_member_status` | `invited`, `requested`, `confirmed`, `waitlisted`, `offered`, `declined`, `expired`, `cancelled` | GroupMember (P3) |
| `group_member_source` | `public_page`, `leader`, `agent` | GroupMember (P3) |
| `traveler_age_band` | `adult`, `child` | GroupTraveler (P3) |

---

## 18. PCI & Sensitive Data Handling

This section is the load-bearing security guidance for the model. It applies in addition to general SDLC security practices and supplements the BRD's Section 10.

> **Amended 2026-10-16 — no cardholder data at all.** Ruled by Gyasi (§3.6 grilling). The
> app never accepts, stores, logs or shows a card number, in any form, anywhere. There is no
> Stripe, no vault, no token and no card reveal. With no cardholder data the platform is
> **outside PCI scope**, which is stronger than the SAQ A posture this section used to
> describe. Clients pay suppliers on the supplier's own site, through a pay link on the
> payment milestone (§9.5). The "never store a card number" rule stays as a hard rule, now
> wider: never accept, store, log or display one. A message that
> holds a card number is refused, and never stored (§18.1a, ruled 2026-12-22). The
> subsections below are amended to match; where old text survives, it is marked superseded.

### 18.1 What Lives Where

**From 2026-10-16:**

| Data | Location | Notes |
|---|---|---|
| Card number (PAN), CVC, expiry | **Nowhere in this app** | The client types card details only on the supplier's own site (or a Travefy invoice). No field asks for one and no screen shows one. A message holding one is refused before it is stored; one that arrives by email is masked to its last four before it is stored (§18.1a) |
| Card brand, last 4 | **Nowhere in this app** | There is no stored card to describe |
| Pay link (`payment_milestone.pay_url`) | Our database | Not cardholder data. Advisor-written, audited on every change (§9.5) |
| Supplier payment confirmation (`payment_milestone.paid_reference`) | Our database | Refused if it looks like a card number (§9.5) |

**Superseded 2026-10-16 (kept as a record; none of this exists now):**

| Data | Location | Notes |
|---|---|---|
| Card PAN (full card number) | **Stripe vault only** | Never stored in our database. Never logged. Never passed through our servers except via Stripe Elements / Stripe Mobile SDK tokenization. |
| Card brand, last 4, expiration | Our database (`payment_card` table) | Stripe explicitly returns these as non-sensitive card metadata. |
| Stripe `PaymentMethod` ID | Our database | Opaque token. Useless without our Stripe API keys. |
| CVV / CVC | **Never anywhere** | Stripe doesn't return it and we never request it post-tokenization. |
| Stripe Customer ID | Our database | Used to look up the card at Stripe at use-time. |
| Stripe API keys | Vault (e.g., Doppler / AWS Secrets Manager / 1Password Vault) | Never in source control; never in the database; injected as env vars only. |

The "never in our database" rule for the PAN is the single most important architectural decision in the data model.

> **Amended 2026-10-16.** The rule is now wider and simpler: the PAN is never in this app at
> all, not in our database and not passing through our servers. Nothing above about Stripe
> tables, tokens or keys applies.

### 18.1a One rule finds a card number: the guard refuses, the maskers mask

*Added 2026-10-16, after the §3.6 review.* The guard on `payment_milestone` (§9.5) and every
masker that copies a client's words out of a thread find a card number the same way:

- A **run** is ASCII digit groups (`0-9` only) joined by up to three spaces, dots, dashes or
  no-break / thin spaces. Letters, underscores and other punctuation end a run but never hide
  one, so `ref4111…` and `x_4111…` are still found. Fullwidth and other non-ASCII digits are not
  digits here, in any twin, so the twins cannot disagree.
- **Every span of whole groups** in a run is tried, from every starting group. A span that
  joins to 13 to 19 digits and passes Luhn is a card number. So a short number in front
  ("Paid 12 4111…") cannot swallow the card the way one greedy match used to.
- The **guard** refuses the text (the advisor is typing; say no and say why). The **maskers**
  replace each span with `•••• ` and its last four digits, keeping the text around it. From each
  start the longest valid span is masked, and the search goes on after it.

> **DECIDED 2026-12-22: a message that holds a card number is refused, never stored.** Until
> now the thread kept what the sender typed and only the copies (push, email, notification)
> were masked. Now, wherever a person is writing, the server says no before anything is written
> and explains what to do instead: take the number out and send it again, because the advisor
> never asks for one and payment happens on the supplier's own page. This covers a traveler's
> message, the advisor's message and internal note, and the words of an automatic reply (they
> become a message, §12.12). It is a 400 whose `detail` is the sentence the person reads. The
> API sends back that sentence and nothing else; what happens to the words still in the box is
> up to the page or the phone.
>
> **An emailed reply is the one exception.** Nobody is at a form to ask again, so `email-inbox`
> masks the number to its last four and stores the masked words (§12.10).
>
> The maskers stay. They still cover a message stored before this rule, and any writer added
> later that forgets the guard.

**Messages are refused by a stricter rule (2026-12-22).** The rule above errs toward hiding more,
which is right for a masker. It is too loose for refusing a whole message: by chance it fits one
13 digit ticket number in ten, and more dates and phone numbers than that. So a message, an internal
note and an automatic reply are refused only when a span the rule above could find also:

- starts like a real card brand and is as long as that brand's numbers: Visa `4` (16 or 19),
  Mastercard `51` to `55` and `2221` to `2720` (16), Amex `34` and `37` (15), Discover `6011`,
  `644` to `649` and `65` (16 to 19), Diners `300` to `305`, `36`, `38` and `39` (14 to 19), JCB
  `3528` to `3589` (16 to 19), UnionPay `62` (16 to 19); and
- is written the way a card is: in one piece, or in groups of 4-4-4-4 (with a last group of 1 to
  3 for a longer number), 4-6-5 or 4-6-4.

Every span is tried, not only the longest, so an expiry date typed after the number does not hide
it. Everything the strict rule refuses, the loose rule would have masked. The strict rule lives in
Go only (`carddigits.LooksLikePaymentCard`); it has no SQL or Kotlin twin yet. Leads, pay links and
every masker stay on the loose rule.

**What neither rule sees.** A number with its groups split by a line break, a tab, a slash or an
invisible character, or typed in full-width digits, is neither refused nor masked. That includes an
emailed reply where the mail program wrapped the line in the middle of the number: it is stored as
it came. Closing this means changing the separators in SQL, Go and Kotlin together, and is open.

| Where | Refuses or masks | Code |
|---|---|---|
| `payment_milestone` pay link, confirmation, note | Refuses | SQL `public.text_has_card_digits`; Edge `hasCardNumber` (`_shared/cardDigits.ts`, via `payLink.ts`); web `looksLikeCardNumber` (`lib/trips/payLink.ts`) |
| `lead_message.body`, `lead.phone`, `lead.close_note` (§11, 2026-10-21) | Refuses | SQL CHECKs on `public.text_has_card_digits`; Edge `hasCardNumber` in `_shared/lead.ts`. A message box open to anyone is where a card number is most likely to be pasted, and nothing has been stored yet, so refusing keeps it out entirely |
| `message.body` from a traveler (`trip-message`) and from the advisor, internal notes included (`agent-message`) (§12.2, 2026-12-22) | Refuses, by the strict rule | Go `carddigits.LooksLikePaymentCard`, via `tripmessage` and `message.ReadMessageBody` |
| `agent_time_off.auto_reply_text` (§12.12, 2026-12-22) | Refuses, by the strict rule | Go `carddigits.LooksLikePaymentCard`, via `agentsettings.ReadAutoReply` |
| `message.body` from an emailed reply (§12.10) | Masks, before it is stored, when the number is on one line | Go `carddigits.MaskCardNumbers` in `emailinbox` |
| Web push and FCM message body (§12.7) | Masks | `maskCardNumbers` in `_shared/cardDigits.ts`, re-exported by `push.ts` |
| Email outbox body and subject (§12.8) | Masks | the same `maskCardNumbers` (`email.ts`) |
| Phone notification text | Masks | `maskCardNumbers` in mobile `domain/agent/AgentNotifications.kt` |

A number that fails Luhn (a long supplier reference, or a card typed with a wrong digit) is
neither refused nor masked. That is the price of letting real references through.

### 18.2 Encryption at Rest

The Postgres tablespace is encrypted at rest by the managed Postgres provider (RDS, Supabase, etc.). On top of that, specific fields marked Sensitive PII or Tokenized use **column-level encryption** via `pgcrypto` and a backend-managed data encryption key (DEK) wrapped by a key management service (KMS) key. The fields requiring column-level encryption:

- `mfa_device.secret_encrypted`
- `companion.passport_number_encrypted`
- `travel_document.document_number_encrypted`
- `integration.credentials_encrypted`
- `agent_availability.calendar_sync_refresh_token_encrypted`
- Token hashes for invitations and magic links

Column-level encryption is bytea storage with `pgcrypto.pgp_sym_encrypt/decrypt` using a backend-only DEK. The KMS-wrapped DEK is loaded once at backend startup.

### 18.3 Audit-Logged Access

Reading any of these tables/fields generates an `audit_event`:

- ~~Any `payment_card` row read by an agent~~ (retired 2026-10-16: the table is dropped)
- ~~Any reveal of a card via Stripe `PaymentMethod` retrieval~~ (retired 2026-10-16: there is no reveal)
- Any change to a payment milestone's pay link, and any paid mark (added 2026-10-16; these are write audits, see §9.5)
- Any `companion.passport_number_encrypted` decryption
- Any `travel_document.document_number_encrypted` decryption
- Any bulk client list export
- Any commission record edit (financial integrity)

### 18.4 MFA Step-Up

A second MFA challenge is required (regardless of session state) for:

- ~~Card reveal (Section 9.4 Reveal Card Number screen)~~ (retired 2026-10-16: Screen 3.6.4 is removed and there is no reveal)
- Inteletravel CSV import that affects already-marked-received commissions
- Client account merge
- Deletion of any audit log retention exception

### 18.5 Erasure & Export

GDPR/CCPA-style data rights are implemented as follows:

**Export.** Any client can request a full data export via Account → Privacy & Data Export. The export contains every Client, TravelPreference, Companion, TravelDocument, Trip, Itinerary, PaymentCard (token references only — no PANs), CardAuthorization, CardUseEvent, Conversation, Message, Document, SavedSearch, and Favorite row associated with their account. Delivered as a downloadable ZIP within 30 days.

> **Amended 2026-10-16.** PaymentCard, CardAuthorization and CardUseEvent leave the export
> list (dropped, §9.1 to §9.4). PaymentMilestone joins it, with the client-visible columns
> only (`paid_note` stays out). The Stripe Customer step in the erasure list below is
> superseded: there is no Stripe Customer and no PaymentCard row to revoke.

**Erasure.** A client may request deletion. On approval:
- PII fields on Client, Companion, TravelDocument, Message, etc., are replaced with `deleted_user_<id>` placeholders.
- Trip, Commission, and CardUseEvent records are retained (financial/tax requirement) but PII is scrubbed.
- AuditEvent rows are retained in full — audit logs are explicitly excluded from erasure (PCI/SOX-aligned posture).
- Stripe Customer is deleted via Stripe API; PaymentCard rows are marked `revoked` with `revoked_reason = 'client_erasure_request'`.

### 18.6 Retention

| Data Class | Retention |
|---|---|
| AuditEvent | 7 years for general events; 10 years for card-related events (none written after 2026-10-16) |
| ~~CardUseEvent~~ | Retired 2026-10-16; the table is dropped (§9.4) |
| AuthEvent (failed logins) | 1 year |
| Session | 90 days post-revocation |
| Soft-deleted Client/Trip/etc. PII | Until erasure requested, otherwise indefinite |
| Document blobs (S3/R2) | Indefinite while not erasure-requested; tiered to cold storage after 2 years of inactivity |

---

## 19. Multi-Tenancy & Sharing Model

At MVP, there's one agent (Gyasi). The model is built so adding more agents is straightforward.

### 19.1 Ownership

Every entity that "belongs to" the business carries an `agent_id` either directly or via its parent. The query layer always filters by `agent_id` based on the authenticated user's owned agency.

Tables with direct `agent_id`:
- `client`
- `trip` (denormalized from `client` for query speed)
- `commission`
- `lead`
- `conversation`
- `message_template`
- `agent_availability`
- `trip_template`

Tables that scope via parent FK:
- `travel_preference`, `companion`, `travel_document`, `client_invite` → `client.agent_id`
- `trip_component` → `trip.agent_id`
- `itinerary*` → `trip.agent_id`
- ~~`payment_card` → `client.agent_id`~~ (dropped 2026-10-16, §9.1)
- ~~`card_authorization`, `card_use_event` → `trip.agent_id`~~ (dropped 2026-10-16, §9.2, §9.4)
- `document` → `client.agent_id` or `trip.agent_id`
- `payment_milestone` → `trip.agent_id`
- `testimonial` → `agent_id` directly (denormalized, for the approval queue)
- `message_attachment` → `message` → `conversation.agent_id`

### 19.2 Sharing (Future)

Phase 3 may introduce shared clients (two agents on the same household, agent-handoff for vacation coverage). The shape will likely be:

```sql
CREATE TABLE client_share (
    client_id      uuid REFERENCES client(id),
    shared_with_agent_id uuid REFERENCES agent(id),
    permission     text NOT NULL CHECK (permission IN ('read', 'write')),
    expires_at     timestamptz,
    PRIMARY KEY (client_id, shared_with_agent_id)
);
```

Implementing this in MVP is unnecessary but the data model leaves room.

### 19.3 Whitelabel / Multi-Agency (Phase 4)

If Story-Tail Adventures ever offers the platform to other agencies, the right move is to introduce a top-level `agency` table that every `agent`, `client`, and `trip` references. That's a non-trivial migration but it's a self-contained one; we explicitly do not pre-build it.

---

## 20. Audit & Soft-Delete Patterns

### 20.1 Soft Delete

Use `archived_at` (not `deleted_at`) on:

- `client`
- `agent` (P3)
- `trip`
- `trip_component`
- `trip_template`
- `lead`
- `conversation`
- `message`
- `message_template`
- `document`
- `companion`
- `travel_document`
- `feature_flag`
- `cruise_line` (P2)
- `cruise_ship` (P2)
- `cruise_port` (P2)
- `cruise_sailing` (P2)

Queries default to filtering `archived_at IS NULL`. Restoration is straightforward (clear the timestamp).

### 20.2 Hard Delete (Rare)

Hard delete is reserved for:

- `session` (after retention window)
- `auth_event` (after retention window)
- `audit_event` (after retention window — administrative purge only, never user-initiated)
- True erasure requests that anonymize but retain financial rows

### 20.3 Audit Trigger Pattern

Every write to a tracked table emits an `audit_event` row. The backend handles this in a
"with-audit" wrapper around domain mutations rather than via Postgres triggers — easier to
test, easier to evolve, easier to attach domain context. That wrapper is
`withAudit()` in `supabase/functions/_shared/audit.ts`; there is no separate Ktor service
(see `docs/Tech-Recommendations.md` — the backend is Supabase Edge Functions). Postgres
triggers remain available as a defense-in-depth backstop on the most sensitive tables
(`payment_card`, `card_authorization`, `commission`).

> **Amended 2026-10-16.** `payment_card` and `card_authorization` are dropped (§9.1, §9.2).
> The sensitive tables are now `commission`, `client` and `payment_milestone`. A
> `payment_milestone` pay link or paid mark writes its `audit_event` row inside the same SQL
> function as the change (§9.5), the way the commission writes do, rather than through the
> Edge Function wrapper alone.

> **Amended 2026-11-06.** The backend is moving from Edge Functions into one Go service
> (`docs/GO-MIGRATION.md`, ruling 8). `withAudit()` and its siblings port to
> `web/internal/audit` with the same columns and metadata. Until a function is ported, its
> Deno wrapper is still the writer. SQL functions that take `p_audit_id` do not change.

### 20.4 Versioning for Optimistic Concurrency

Tables with a `version` integer:

- `client`
- `trip`
- `itinerary`

Reads return the current `version`. Writes include the `version` and increment it; the backend rejects writes whose incoming `version` doesn't match the stored value. The client surfaces a "this was updated elsewhere" conflict and offers to refresh.

---

## 21. Implementation Notes — KMP (Mobile) + TypeScript (Backend + Web)

> **Amended 2026-11-06.** The web app and the backend are moving to one Go service
> (`docs/GO-MIGRATION.md`). It is built in `web/`, holds both the pages and the API mobile
> calls, and becomes `web/` once Next.js and `supabase/functions/` are deleted. Until then the
> layout below is still what runs. The rules in this section (column grants, server-only types,
> UUID v7) apply to the Go code unchanged.

### 21.1 Repo Layout

The project lives in a monorepo with four sub-projects. KMP covers mobile only; backend is TypeScript (Supabase Edge Functions); web is TypeScript (Next.js).

```
storytail/
├── mobile/                            # KMP + Compose Multiplatform (Android + iOS only)
│   ├── shared/
│   │   └── src/commonMain/kotlin/com/storytail/
│   │       ├── domain/                # Trip, Client, Card, Commission, ...
│   │       ├── enums/                 # TripStatus, ClientStatus, ...
│   │       ├── api/                   # API clients calling Supabase + Edge Functions
│   │       └── util/                  # Money (value class), Uuid, Phone
│   ├── androidApp/
│   └── iosApp/
│
├── web/                               # Next.js + React + TypeScript
│   ├── app/                           # App Router pages
│   ├── components/
│   ├── lib/
│   │   └── supabase.ts               # Supabase JS SDK initialization
│   └── types/                         # Auto-generated from contracts/
│
├── supabase/                          # Supabase project
│   ├── migrations/                    # SQL migrations (supabase db push)
│   ├── functions/                     # Edge Functions (Deno + TypeScript)
│   │   ├── _shared/                   # Shared utilities (audit, auth, email, push)
│   │   ├── agent-trip/                # Includes the milestone pay link + paid writes (§9.5)
│   │   ├── commission-import/
│   │   └── travel-api-proxy/
│   ├── seed.sql
│   └── config.toml
│
└── contracts/                         # Shared API contract
    ├── openapi.yaml                   # Source of truth for the API surface
    ├── ts/                            # Auto-generated TypeScript types
    └── kotlin/                        # Auto-generated Kotlin types for mobile
```

> **Amended 2026-10-16.** The tree above no longer lists `stripe-setup-intent`,
> `stripe-vault-forward` or `stripe-reveal-pan`. None of them was ever built, and none will
> be: Stripe left the stack (§9, §18). The built `card-authorization` and `payment-wallet`
> functions are removed along with the four card tables. The real list of functions is
> `supabase/functions/`; this tree is a sketch, not an inventory.

Top-level tooling: Turborepo or Nx for the monorepo; `npm` workspaces for JS package management; Gradle for the mobile sub-project; `supabase` CLI for the database and Edge Functions.

### 21.2 Server-Only vs Client-Visible Types

Not every database column appears in API responses. The discriminator is "does the client ever need to see this?"

Stays server-side only (lives in the Postgres schema; not exposed in any API response):

- `account.password_hash` (Supabase Auth manages this; not in our schema)
- `account.auth_provider_id`
- `mfa_device.secret_encrypted` (raw bytes never leave server)
- `agent_invitation.token_hash`
- ~~`authorization_request.token_hash`~~ (table dropped 2026-10-16, §9.3)
- ~~`payment_card.stripe_payment_method_id`~~ (table dropped 2026-10-16, §9.1)
- ~~`payment_card.stripe_customer_id`~~ (table dropped 2026-10-16, §9.1)
- `payment_milestone.paid_note` (added 2026-10-16: the advisor's own note; the client column grant leaves it out, §9.5)
- `integration.credentials_encrypted`
- `audit_event` (mostly — agents may see some via Client Activity Log via a sanitized endpoint)

Enforcement: **column GRANTs**, not RLS.

This distinction is load-bearing and this paragraph used to get it wrong — it said RLS policies were what kept these columns from client roles. **RLS cannot restrict columns.** A policy decides which *rows* a role may see; once a row is visible, every column the role holds a privilege on comes with it. A reader implementing the old sentence literally would add a `SELECT` policy, believe the server-only list was still protected, and ship `stripe_payment_method_id` to a browser.

The mechanism is:

1. `REVOKE ALL ON <table> FROM anon, authenticated` — this must come **first**. `REVOKE SELECT (col)` is a no-op against a standing table-level grant, so revoking a column from a table the role still holds wholesale does nothing at all.
2. Then either `GRANT SELECT (col, col, …)` naming exactly the client-visible columns, or no grant at all for tables a client never reads directly.

Both shapes are in the schema: `20260905171542_client_column_grant.sql` and `20260907031255_trip_read_policies.sql` do the revoke-then-column-grant for `client`, `trip`, `conversation` and nine more; `20260909001124_cruise_catalog.sql` and `20260917090000_payment_domain_lockdown.sql` do the revoke-with-no-grant for tables read only by Edge Functions.

RLS still matters and stays enabled everywhere — it is what scopes rows to their owner, and it is the second layer if a grant is ever widened by mistake. It is simply not what protects a column.

The payment domain went from 2026-05-14 to 2026-09-17 with RLS enabled, zero policies and a live table-level `SELECT` grant to both `anon` and `authenticated` covering both Stripe columns and `authorization_request.token_hash`. Nothing leaked — zero policies fails closed — but the first `SELECT` policy anyone added would have opened it. `supabase/tests/rls_payment.sql` now asserts a privilege *error* rather than an empty result, because a zero-row answer and a permission-denied answer are different claims.

Edge Functions run with the `service_role` key (server-side only, never exposed), which bypasses both RLS and grants, and read these columns when they need to.

> **Amended 2026-11-06.** As functions move into the Go service, the key moves with them: it
> lives in Render's env and only `web/internal/api/...` can reach it. A test fails the build
> if any page handler imports the service client, so pages keep reading with the visitor's own
> token and stay under RLS and these grants.

> **Amended 2026-10-16.** The payment-domain history above is kept as the reason column
> grants matter, but the tables it describes are dropped (§9.1 to §9.4), and
> `supabase/tests/rls_payment.sql` goes or is rewritten with them. The lesson carries over to
> `payment_milestone`: its client grant names columns, so `paid_note` stays hidden even
> though a client can see the row.

### 21.3 Value Classes for Domain Primitives

Kotlin value classes (`@JvmInline value class`) wrap primitive types where the type system can add safety at zero runtime cost:

```kotlin
@JvmInline @Serializable value class Cents(val value: Long) {
    operator fun plus(other: Cents) = Cents(value + other.value)
    fun toDollars(): Double = value / 100.0
}

@JvmInline @Serializable value class Uuid(val value: String)

@JvmInline @Serializable value class Iso4217(val code: String) {
    init { require(code.length == 3) }
}
```

This prevents bugs like passing a phone number where an email belongs, or accidentally treating cents as dollars.

### 21.4 Serialization

All shared types are `@Serializable` (kotlinx.serialization). The backend's Ktor endpoints serialize directly to/from these types. The mobile and web apps deserialize the same types — guaranteed schema parity by construction.

### 21.5 Offline Cache (Mobile)

**Phase note:** The cache architecture described here is **Phase 1 (MVP)** — it makes mobile feel responsive and resilient to brief drops in connectivity. The dedicated offline *user experience* (the Offline Itinerary View screen, the visible "Last synced" indicators, the queued-action handling) ships in **Phase 3** per BRD Section 13.3 and Screen Inventory Section 2.7.1.

SqlDelight is used in the shared module's mobile target to cache the client-facing data (Trip, Itinerary, Conversation, PaymentMilestone; PaymentCard metadata was dropped 2026-10-16) for offline use. The schema is **not** the same as the server Postgres schema — it's a denormalized read-optimized cache. Sync logic compares server `updated_at` with cached values to decide what to fetch.

### 21.6 ID Generation

UUID v7 is generated client-side where possible (avoids round-trip when creating an offline draft). Backend validates that the UUID's embedded timestamp is sane (within the last hour) on insert.

---

## 22. Migration & Versioning Strategy

### 22.1 Migrations

Schema migrations live in `supabase/migrations/` and follow Supabase CLI conventions (`<timestamp>_<name>.sql`, e.g., `20260514120000_initial.sql`). Migrations are applied via `supabase db push` in development, and in production by Supabase's GitHub integration on merge to the `production` branch — not by GitHub Actions, which owns only the frontend deploy. Migrations are forward-only in production; a down migration is allowed only in development branches.

The Supabase CLI also generates TypeScript types from the database schema (`supabase gen types typescript`) — those generated types feed into the Next.js web app and the Edge Functions for type-safe database access.

> **Amended 2026-11-06.** Both consumers go away with the Go move (`docs/GO-MIGRATION.md`
> Phase 6). The Go code uses hand-written structs next to each caller, with every `*_cents`
> field an `int64`, never decoded through `any`.

**New objects in `public` start closed** (since 2026-12-22). A new function, table or sequence has
no rights for `anon` or `authenticated` until its migration grants them, and `service_role` keeps
its access. Row security has no default: each new table still needs `ENABLE ROW LEVEL SECURITY`.
`supabase/tests/public_schema_closed_by_default.sql` lists every function `authenticated` may run
and fails on one that is not on the list, or on a table with row security off.

### 22.2 Phasing the Schema

Phase 1 migrations create:
- All Identity, Client, Agent, Trip, Payment, Commission, Communication, Document, System tables.

Phase 2 migrations add:
- Lead, LeadSource, SavedSearch, Favorite, Integration.

Phase 3 migrations add:
- TripGroup, GroupLeader, GroupOption, GroupMember, GroupTraveler, GroupMemberFlag, and the §16.7 columns on Trip and TripComponent. **Scheduled as the first feature after the P1 release** (Gyasi, 2026-10-14), ahead of the rest of Phase 3.
- AgentInvitation, ClientShare (if pursued).

Each entity in this document is tagged with its phase; the implementation team can sequence migrations accordingly.

### 22.3 Backward-Compatible Changes

Three rules for changes once data exists:

1. **Adding a column is safe** if it's nullable or has a default.
2. **Renaming a column is two migrations** — add the new column, backfill, deploy code that writes to both, drop the old column in a later release.
3. **Changing a column type or adding a NOT NULL** requires a backfill migration first, then the constraint change.

### 22.4 Enum Evolution

Postgres enums can be extended with `ALTER TYPE ... ADD VALUE`, but only one value at a time and it can't be done inside a transaction in older Postgres versions. For frequently-evolving lookup-style values (`document_kind`, `event_type`), the model uses CHECK-constrained text instead of true enums; for stable values (`trip_status`, `user_role`), it uses real enums.

### 22.5 Foreign Key Indexes

Postgres does not index a foreign key by itself. Without one, deleting or merging a parent row
reads the whole child table. These were added on 2026-12-22, on top of each entity's **Indexes:**
line, and are named `<table>_<column>_fk`. A nullable column is indexed only where it is not null.

| Table | Columns |
|---|---|
| `client_note` | `client_id` |
| `itinerary_activity` | `itinerary_day_id`, `component_id` |
| `message` | `sender_user_id` |
| `trip_component` | `supplier_id` |
| `commission` | `component_id`, `import_id` |
| `document` | `owner_user_id` |
| `travel_document` | `companion_id`, `document_id` |
| `testimonial` | `trip_id` |
| `push_outbox` | `conversation_id`, `latest_message_id`, `lead_id`, `trip_id` |
| `email_outbox` | `client_user_id`, `conversation_id`, `latest_message_id` |
| `email_token` | `client_user_id`, `conversation_id` |
| `agent_alert_email` | `conversation_id`, `lead_id`, `trip_id` |
| `agent_auto_reply` | `conversation_id`, `message_id` |
| `inbound_email` | `message_id` |

Keys left without an index, and why, are listed in migration `20261222175240`. Index a new foreign
key on any table that grows; `supabase/tests/foreign_key_indexes.sql` holds the list above.

---

## 23. Open Questions

Decisions that should be settled with the implementation team before initial migrations are written.

**Address normalization.** Should we use a single Address table referenced by Client (and later by Companion if needed), or embed an address jsonb on each entity that needs one? The current model uses a separate table for clarity but the trade-off is one extra join in common queries.

**Trip Component subtypes.** ~~Decision deferred until a real component-add UI is designed.~~ The `trip_component.payload` jsonb keeps subtype detail in one table; an alternative is dedicated tables (`flight_component`, `hotel_component`, ...) for stronger typing. The jsonb approach matches typical agent CRM patterns and is much simpler operationally, but loses some database-level validation.

> **Settled 2026-09-27 — `payload` jsonb stays, and no subtype tables are added.** The
> condition this was waiting on has arrived: Screen Inventory §3.4.4 and the seven component
> sheets (§3.4.5–§3.4.11) are the component-add UI, and they are being built now.
>
> **Seven kinds, one table.** `component_kind` is
> `flight, hotel, cruise, transfer, excursion, insurance, custom`, and the columns every kind
> shares are already on the row and already typed — `start_date`, `end_date`, `start_time`,
> `end_time`, `location`, `confirmation_number`, `cost_cents`, `commission_pct`,
> `commission_cents`, `currency`, `supplier_id`, `order_index`. What `payload` carries is the
> handful of fields one kind has and the others do not: a flight's PNR and seats, a cruise's
> ship and cabin, a policy number. Seven tables to type those would be seven joins on a read
> whose whole job is "list this trip's components in order", and `agent_trip_components()`
> would become a seven-arm union.
>
> **What this gives up, stated plainly:** Postgres will not stop a malformed `payload`. The
> validation lives in the Edge Function, the same place `important_dates` is validated
> (§6.1 took this trade first, for the same reason and at a smaller scale). That is a real
> loss and the reason this was an open question rather than an obvious call.
>
> **The boundary that keeps it honest:** anything a QUERY needs — filtered, sorted, summed,
> or joined — gets a column, not a payload key. `payload` is for detail a screen renders and
> nothing aggregates. A field that starts in `payload` and later needs filtering is a
> migration, not a reinterpretation of the jsonb.
>
> **`custom` is where the prototype's eighth kind lands.** `design/source-prototype`'s
> `A3410_AddDining` draws a dining sheet and `A344_TripBuilder` lists "Dining · manual"; there
> is no `dining` value in `component_kind` and none is being added. A dinner reservation is a
> `custom` component, which is what §3.4.11 Other/Custom is for.

**Money representation.** The model uses `bigint` cents with an explicit `currency char(3)`. An alternative is `numeric(15,4)` for higher precision. For a USD-dominated travel business, cents are sufficient and arithmetic-safer; revisit if EUR/multi-currency volume grows.

**Itinerary as derived vs stored.** The current model stores Itinerary explicitly because agents heavily edit it. An alternative is to derive it on the fly from TripComponents + a small "narrative overlay" table. Storing makes editing simpler but creates a sync responsibility when components change. The current approach is correct for Travefy-equivalence; revisit if it becomes a source of bugs.

**Conversation scoping.** A conversation belongs to one client and optionally one trip. Should a conversation be able to span multiple trips for the same client? Current model says no — that case is handled by separate conversations. Decision: stick with one-trip-per-conversation; revisit only if clients ask.

**Inteletravel API access.** If Inteletravel exposes a commission API (currently they do not), the `commission_import` model becomes a simple poller rather than a CSV import. Don't pre-build for an API that doesn't exist; revisit when Inteletravel signals plans.

**Search result caching.** The model includes `Favorite.snapshot` (cached display payload) but not a fuller search-result cache. A separate `search_cache` table keyed by `(provider, query_hash)` with TTL might reduce API costs. Defer to Phase 2 when actual API costs become measurable.

**Soft-delete cascade behavior.** If a Client is archived, should their Trips be auto-archived too? The current model says no — trips remain queryable for reports — but the agent UI should clearly indicate "client archived" on those trips. Confirm with the agent UX.

**Multi-currency on Trip.** ~~The model has one `currency` per Trip. In practice a single trip can have suppliers quoting in different currencies (a Caribbean resort in USD plus a European insurer in EUR). The Trip's currency is the "presented to client" currency; individual TripComponents may have their own currency in the payload. Confirm this is the right modeling.~~ **ANSWERED, twice, and the answer is no.** The suggestion that components may carry their own currency was already contradicted by shipped code before this line was corrected: `trip_component_currency_matches_trip` (`20260928100000`) and `payment_milestone_currency_guard` (`20260929100000`) both REFUSE a child row whose currency differs from its trip's, because summing across currencies needs an FX rate that is nowhere in this schema and silently dropping the odd one out would make the headline total omit a cost the advisor entered. Then `20260930100000` settled the parent too: `CHECK (currency = 'USD')` on `trip`, per BRD §4.3. One trip, one currency, and that currency is USD.


**Group trips: open questions for the build (§16, added 2026-10-14).** Settle these before
the §16 migration is written. The first four were settled with Gyasi the same day.

- ~~**Master trip as a Trip, or as a TripTemplate?**~~ **Settled 2026-10-14: a Trip.**
  §16.7 makes `trip.client_id` nullable and every agent aggregate excludes
  `is_group_master`, with a test per surface. A template cannot carry rule 2, because
  templates are not live-linked and their payload is read-only (§8.6).
- ~~**A general `trip_traveler` table?**~~ **Settled 2026-10-14: no, keep
  `group_traveler`.** It stays keyed to the party, because a waitlisted party has names but
  no Trip. Build `trip_traveler` only when ordinary trips need named travelers, and copy a
  party's names into it when the party gets its Trip (§16.5).
- ~~**Which leader's note leads the page?**~~ **Settled 2026-10-14: the agent can pick.**
  New nullable `trip_group.featured_leader_id`. When it is empty or points at a removed
  leader, the earliest claimed leader leads (§16.1, §16.2).
- ~~**Where an expired offer sends the party.**~~ **Settled 2026-10-14: the back of the
  line.** The party returns to `waitlisted`, last on its option's line, and is told it can
  leave the list. The agent can move it up by hand (§16.4, §16.8 Timers).
- **The reply-time and confirmation-time promises** on the public page. None is shown
  today, on purpose. If one is added, it needs a number someone measured.

**Email (§12.8 to §12.10, added 2026-10-16).** Settle before the Stage 4 migration is written.

- ~~**Clients with no account.**~~ **Settled 2026-10-16 (Gyasi): skipped, with a warning.**
  A client who cannot sign in gets no email (no row is queued): the link needs a
  session and a reply needs a `message.sender_user_id`. The advisor's thread says so above the
  reply box ("Kai can't sign in yet, so replies won't reach them by email"). The fix is inviting
  them (§6.7), never emailing an unverified address.
- ~~**Should the advisor see that an email went?**~~ **Settled 2026-10-16 (Gyasi): yes.** An
  "Emailed" mark under each advisor reply that an email carried, read from
  `message.emailed_at` (§12.2), which `email-dispatch` stamps when IONOS accepts the email. A
  column rather than a lookup into §12.8, whose finished rows are deleted after 30 days.
  Advisor-only (the client never sees it); web and phone.

---

## 24. Cruise Catalog Domain (Phase 2)

Provider-sourced cruise content, populated by a scheduled sync rather than by a human or a
request-time proxy. The architecture, and these entity names, come from
`Free-Travel-APIs.md` §10.1 ("Sync, don't proxy") and §4.7; §1.0 fixes the scope: *cruise
line, ship, itinerary (ports and sailing dates), price optional, no cabin availability, no
booking.*

**Numbered 24 rather than inserted near the Search domain on purpose.** Sections 15, 19, 20
and 21 are referenced by number from `CLAUDE.md`, from Edge Function comments, and from the
`supabase-reviewer` and `audit-pci` skills. Renumbering to put this in domain order would
invalidate every one of those references to buy nothing.

### 24.0 Four rules this domain exists to obey

1. **The raw payload is stored beside the normalised row.** A mapping bug becomes a
   re-derivation instead of a re-fetch against a quota (§10.1).
2. **Provider ids are external references, never primary keys.** Every table has its own
   UUID v7 `id` plus a `(provider, provider_key)` pair — the same shape
   `favorite.entity_key` ("API-source-specific stable ID") and
   `trip_component.api_source` / `api_reference` already use.
3. **Curated content wins over synced content, as a layer rather than an edit.** Nothing the
   sync writes may clobber an editorial decision. `cruise_line.slug`, `display_order` and
   `is_booked` are ours, as are `cruise_ship`'s four `image_*` columns; the provider never
   sets any of them. The mechanism is the mapper's payload rather than a grant: PostgREST
   builds an upsert's `DO UPDATE SET` from the keys actually present, so a column the mapper
   omits keeps its stored value on conflict. `supabase/tests/constraints_cruise_fleet.sql`
   asserts that a sync-shaped write leaves the imagery alone, because nothing else would.
4. **Provider vocabularies are `text`, not enums.** Company slugs, locales, cabin codes,
   destinations and port names all belong to the provider and grow without notice. Per §22.4
   these are the "frequently-evolving lookups" case — and the failure mode of an enum here is
   a sync that dies on a cabin tier a cruise line invented last week. Only the three
   vocabularies this platform owns (`cruise_sync_endpoint`, `cruise_sync_status`,
   `cruise_sync_trigger`) are real enums.

### 24.1 CruiseLine

**Purpose:** A cruise line as both editorial and synced content. This is the table behind the
"lines we book" chip row on Screen 2.0.9, and the answer to "which lines, and what date range
do we have for each" — the departure window in `earliest_departure` / `latest_departure` is
the "dates" half of the catalog.

**Phase:** P2

**Why this is not `supplier`.** `supplier.kind` already has a `cruise_line` value, but
`supplier` is Internal commission-and-payment plumbing (`default_commission_pct`,
`payment_portal_url`, `payment_api_endpoint`) with a lookup-table access posture. This table
is public-facing catalog content on a refresh cadence. They are different things with
different sensitivity, so this is a separate table with an optional FK to it, not a
projection over it.

**Why `slug` is ours and `provider_key` is theirs.** `web/content/public/cruise-lines.ts`
already ships eight URL-stable slugs. The provider's `company` values agree on four
(`royal-caribbean`, `princess`, `carnival`, `holland-america`) and disagree on three
(`celebrity-cruises`, `disney-cruise-line`, `ncl` against `celebrity`, `disney`,
`norwegian`). It also has three lines Story-Tail does not book (`costa`, `msc`, `aida`) and
is missing one it does: **Virgin Voyages has no provider coverage at all.** A synced row can
therefore never be the whole story, which is rule 3 in concrete form.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | UUID v7, ours |
| `slug` | `text` | No | Public | **Ours.** URL-stable, unique. Matches `CRUISE_LINES` where they overlap |
| `name` | `text` | No | Public | Display name |
| `supplier_id` | `uuid` | Yes | Internal | FK → Supplier, when a commission relationship exists |
| `display_order` | `integer` | No | Public | Editorial ordering; the provider never sets it |
| `is_booked` | `boolean` | No | Public | True for a line Story-Tail actually books. Editorial |
| `ship_count` | `integer` | Yes | Public | Provider-reported |
| `sailing_count` | `integer` | Yes | Public | Provider-reported |
| `destination_count` | `integer` | Yes | Public | Provider-reported |
| `earliest_departure` | `date` | Yes | Public | Start of the provider's coverage window |
| `latest_departure` | `date` | Yes | Public | End of the provider's coverage window |
| `destinations` | `text[]` | No | Public | Default `{}` |
| `locales` | `text[]` | No | Public | Markets the provider covers for this line |
| `provider` | `text` | Yes | Internal | `track_cruises`. Null on a purely curated row |
| `provider_key` | `text` | Yes | Internal | The provider's `company` slug |
| `provider_payload` | `jsonb` | Yes | Internal | Raw response, per rule 1 |
| `provider_updated_at` | `timestamptz` | Yes | Internal | Provider's own freshness stamp |
| `synced_at` | `timestamptz` | Yes | Internal | When we last wrote from the feed |
| `first_seen_at` | `timestamptz` | Yes | Internal | — |
| `last_seen_at` | `timestamptz` | Yes | Internal | Drives archival when a row leaves the feed |
| `archived_at` | `timestamptz` | Yes | Public | Soft delete (§20.1) |
| `created_at` | `timestamptz` | No | Public | — |
| `updated_at` | `timestamptz` | No | Public | — |

**Indexes:** unique on `slug`; unique on `(provider, provider_key)` where `provider` is not
null; index on `(is_booked, display_order)` for the chip row.

### 24.2 CruiseShip

**Purpose:** A ship in a line's fleet, with its own coverage window. Filter input for Screen
2.3.4's rail (line, ship, ports, length, departure port).

**Phase:** P2

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | UUID v7 |
| `cruise_line_id` | `uuid` | No | Public | FK → CruiseLine |
| `name` | `text` | No | Public | "Costa Toscana" |
| `slug` | `text` | Yes | Public | Ours, for a future ship route |
| `sailing_count` | `integer` | Yes | Public | Provider-reported |
| `earliest_departure` | `date` | Yes | Public | — |
| `latest_departure` | `date` | Yes | Public | — |
| `image_url` | `text` | Yes | Public | Ship photo. **Curated, never synced.** Pinned by CHECK to `https://upload.wikimedia.org/` |
| `image_credit` | `text` | Yes | Public | Rendered attribution. Required whenever `image_url` is set, and enforced |
| `image_license` | `text` | Yes | Public | Commons' short name — "CC BY-SA 4.0", "Public domain" |
| `image_source_url` | `text` | Yes | Public | The Commons file page, for the credit line to link to |
| provenance columns | — | — | Internal | As §24.1 |
| `archived_at` / `created_at` / `updated_at` | — | — | Public | — |

**Indexes:** unique on `(cruise_line_id, name)`; unique on `(provider, provider_key)` where
`provider` is not null.

**Constraints:** `image_url` must be null or match `^https://upload\.wikimedia\.org/`;
`(image_url IS NULL) = (image_credit IS NULL)`.

**Where the fleet comes from.** Not the sync — Free-Travel-APIs §4.8 measured `/ships` as
unaffordable on the free tier, so it ships disabled and hulls otherwise appear only as stub
rows minted when a sailing names one. The 153 ships across ten lines are curated, inserted by
`20261001130001_cruise_fleet_catalog.sql`, and regenerated by
`supabase/scripts/build-cruise-fleet.mts` from `supabase/scripts/data/cruise_ships.csv`. They
carry a null provenance pair, which keeps them outside `archiveMissing()`, and the sync merges
into them on `(cruise_line_id, name)` rather than duplicating them.

**On the imagery licence.** Every photo is free-licensed and the generator refuses anything it
cannot positively identify as such. The obligation that follows the data is attribution:
`image_credit` must be displayed wherever the image is. For photographs, share-alike binds
derivatives of the photo, not the page carrying it — §8's share-alike caution in
Free-Travel-APIs is about *text*.

### 24.3 CruisePort

**Purpose:** A port the provider knows about, as an embarkation or call. Filter input for
2.3.4, and the eventual pin source for Pattern F's synchronised map (§4.4 of the Screen
Inventory).

**Phase:** P2

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | UUID v7 |
| `name` | `text` | No | Public | Unique. Provider format is "Barcelona, Spain" |
| `sailing_count` | `integer` | Yes | Public | Provider-reported, across all lines. **Only the `/ports` pass measures it.** The two writers that do not (a sailing naming a port in its itinerary, and `ensurePorts`) OMIT the column from their upsert rather than sending NULL, so they leave a measured value alone. Until 20260930110000 they wrote NULL, which erased it: `/ports` runs on a 28-day cadence against weekly sailing syncs, so a measured count survived at most one week in four |
| `latitude` | `numeric(9,6)` | Yes | Public | **Provider supplies none.** Manual or geocoded |
| `longitude` | `numeric(9,6)` | Yes | Public | Same |
| provenance columns | — | — | Internal | As §24.1 |
| `archived_at` / `created_at` / `updated_at` | — | — | Public | — |

Coordinates are nullable and unpopulated on purpose: the map is not built, and inventing
coordinates the provider did not supply would be worse than leaving the pin absent.

### 24.4 CruiseSailing

**Purpose:** One dated departure — the row a client eventually points at when they ask for a
quote.

**Phase:** P2

**The natural key is a triple, not the provider's id.** The provider's spec is explicit that
cruise ids are unique only *per line* — Princess and Holland America both use the `Y731`
voyage-code format — and the same id recurs *per locale* with different pricing and currency.
So uniqueness is `(provider, provider_key, provider_locale)`. Getting this wrong silently
merges two different sailings.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | UUID v7, ours. This is what a Trip would reference |
| `cruise_line_id` | `uuid` | No | Public | FK → CruiseLine |
| `ship_id` | `uuid` | Yes | Public | FK → CruiseShip. Provider's `ship_name` can be null |
| `provider` | `text` | No | Internal | Part of the natural key, so not nullable here |
| `provider_key` | `text` | No | Internal | The provider's `cruise_id` |
| `provider_locale` | `text` | No | Internal | Market; determines `currency` |
| `title` | `text` | Yes | Public | Provider's voyage title |
| `departure_date` | `date` | No | Public | — |
| `duration_nights` | `integer` | Yes | Public | Provider's `duration` |
| `lead_price_cents` | `bigint` | Yes | **Internal** | Lowest per-person fare seen. See below |
| `currency` | `char(3)` | Yes | Internal | ISO 4217, from the locale |
| `lead_price_eur_cents` | `bigint` | Yes | Internal | The provider's cross-market comparable |
| `destinations` | `text[]` | No | Public | Default `{}` |
| `itinerary_url` | `text` | Yes | Public | Deep link to the line's own page |
| `provider_payload` | `jsonb` | Yes | Internal | Raw response |
| `provider_updated_at` | `timestamptz` | Yes | Internal | Feeds incremental sync |
| `synced_at` / `first_seen_at` / `last_seen_at` | `timestamptz` | Yes | Internal | — |
| `archived_at` | `timestamptz` | Yes | Public | Soft delete |
| `created_at` / `updated_at` | `timestamptz` | No | Public | — |

**Why the price is Internal.** `Free-Travel-APIs.md` §10.2 says to give the *public content
types* no price field, and §1.0 makes price optional for cruises; BRD §10.5 forbids charging
a client anything. None of that argues against storing the number — Gyasi quotes from it, and
it is the only figure the provider's own `min_price_eur` / `max_price_eur` filters operate
on. So it is stored, classified Internal, and granted to no client role. If it ever reaches a
public surface it must carry the hedging apparatus `web/content/public/types.ts` already
defines (`pricePlaceholder`, `priceSource`, `priceNote`, `priceAsOf`), because
`Free-Travel-APIs.md:318` is explicit that a displayed price goes stale and re-opens
compliance §9.2.

**Indexes:** unique on `(provider, provider_key, provider_locale)`; `(departure_date)`;
`(cruise_line_id, departure_date)`; `(provider, provider_updated_at DESC)` for the
`sort=updated_at:desc` incremental pass.

### 24.5 CruisePortCall

**Purpose:** One itinerary stop on a sailing, in order. The `port_call` entity named in
`Free-Travel-APIs.md` §10.1.

**Phase:** P2

**`sequence` exists because `day` is not reliable.** The provider documents that `day` is
null whenever the source feed omitted it — *every* Holland America sailing, per its own spec
note — and instructs buyers to treat null as "unknown day" rather than 0 or 1. Ordering an
itinerary by a column that is null for a whole cruise line produces a scrambled itinerary, so
ordering is by `sequence`, which we assign densely from the array position the provider
returned. `day` is preserved as provider data, and is display-only.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | UUID v7 |
| `sailing_id` | `uuid` | No | Public | FK → CruiseSailing, `ON DELETE CASCADE` |
| `port_id` | `uuid` | Yes | Public | FK → CruisePort, when the name resolves |
| `port_name` | `text` | No | Public | Denormalised; the provider sends free text |
| `sequence` | `integer` | No | Public | **Ours.** 1-based array position. Ordering key |
| `day` | `integer` | Yes | Public | Provider's 1-indexed day. Null for all HAL sailings |
| `arrival_at` | `timestamptz` | Yes | Public | Not populated for all lines |
| `departure_at` | `timestamptz` | Yes | Public | Not populated for all lines |
| `created_at` / `updated_at` | `timestamptz` | No | Public | — |

Port calls carry no `archived_at`: they are wholly owned by their sailing and replaced as a
set on each sync, which is why the FK cascades.

**Indexes:** unique on `(sailing_id, sequence)`; index on `(port_id)`.

### 24.6 CruiseSailingCabinPrice

**Purpose:** Per-cabin, per-person pricing for one sailing.

**Phase:** P2

Only `GET /cruises/{id}` returns `cabin_prices_per_person`; the list endpoint omits it to keep
responses lean. So these rows exist only for sailings someone has spent a detail request on —
which on the free tier means the handful a client has asked to be quoted. Absence of rows is
normal and is not an error. The provider also notes Costa's cabin source has been unavailable
since 2026-04-21, so Costa sailings legitimately have none.

`cabin_code` is `text`, not an enum, per §24.0 rule 4: the documented set (`INTERIOR`,
`OCEANVIEW`, `BALCONY`, `MINISUITE`, `SUITE`) is open-ended by the provider's own admission
("plus line-specific tiers like `CONCIERGE`, `AQUA`, `VISTA_SUITE`, `NEPTUNE_SUITE`,
`HAVEN`"), and a new tier must not fail a sync.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | UUID v7 |
| `sailing_id` | `uuid` | No | Public | FK → CruiseSailing, `ON DELETE CASCADE` |
| `cabin_code` | `text` | No | Public | Normalised by the provider, open vocabulary |
| `price_cents` | `bigint` | No | **Internal** | Per person, sailing's local currency |
| `currency` | `char(3)` | No | Internal | — |
| `created_at` / `updated_at` | `timestamptz` | No | Public | — |

**Indexes:** unique on `(sailing_id, cabin_code)`.

### 24.7 CruiseSyncScope

**Purpose:** What the sync is allowed to fetch, as configuration rather than code. One row is
one unit of work.

**Phase:** P2

This table is the reason the free tier is a parameter rather than a constraint baked into the
handler. The provider's BASIC tier allows **100 requests/month at 10 rows/request** — 1,000
rows/month — against a live inventory of **245,020 sailings**, so mirroring it is
arithmetically out of reach (about 20 years) and no batching strategy changes that. What
*is* affordable is the reference catalog: `/cruise-lines`, `/filter-options` and `/coverage`
are unpaginated, so three requests refresh every line, port, destination, locale and
departure window. Ships are the exception — an unscoped `/filter-options` gives ship names
with no company to attach them to, so `cruise_ship` fills from sailing sync (stub rows) or
from a paid-tier `/ships` pass; see §24.2. Measured, not estimated: one `/filter-options` call returns 4,566 ports —
the same set `/ports` would charge 457 requests for, four months of quota. The reference scopes therefore ship enabled and the sailing scopes ship
present-but-disabled; a tier upgrade is an `UPDATE ... SET enabled = true` and a wider
`max_rows_per_request`, not a rewrite.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | UUID v7 |
| `label` | `text` | No | Internal | Human name, for the run log |
| `endpoint` | `cruise_sync_endpoint` enum | No | Internal | Which call this scope makes |
| `enabled` | `boolean` | No | Internal | **Default false.** Nothing runs unless asked |
| `priority` | `integer` | No | Internal | Lower runs first. Reference before sailings |
| `company` | `text` | Yes | Internal | Provider slug; null means all |
| `locale` | `text` | Yes | Internal | Null means the provider default |
| `destination` | `text` | Yes | Internal | Provider destination filter |
| `departure_within_days` | `integer` | Yes | Internal | Rolling window from today. See below |
| `departure_offset_days` | `integer` | No | Internal | Default 0. Where the window opens: this many days out instead of today. Sailing scopes use 90. Must be below `departure_within_days`. See below |
| `max_rows_per_request` | `integer` | No | Internal | Default 10 — the BASIC row cap |
| `max_requests_per_run` | `integer` | No | Internal | Default 1 |
| `cursor` | `text` | Yes | Internal | Persisted `next_cursor`, for resume |
| `cursor_set_at` | `timestamptz` | Yes | Internal | — |
| `high_water_updated_at` | `timestamptz` | Yes | Internal | Newest `updated_at` already ingested |
| `last_run_at` | `timestamptz` | Yes | Internal | — |
| `last_status` | `cruise_sync_status` enum | Yes | Internal | — |
| `last_error` | `text` | Yes | Internal | — |
| `created_at` / `updated_at` | `timestamptz` | No | Public | — |

**The window is rolling, not absolute.** `departure_within_days` rather than a
`departure_after` / `departure_before` pair, because a scheduled job configured with absolute
dates keeps running successfully and silently syncing nothing the moment the window falls
into the past. A rolling window cannot expire.

**Where the window opens decides how far ahead the catalog reaches.** A weekly pass of a few
pages holds about one week of a large line's departures, sorted soonest first. Opened at
today, that week is always *this* week: the cursor never gets ahead of the calendar, and the
first production run (2026-10-10) stored 40 sailings that all left within seven days. So
sailing scopes open their window `departure_offset_days` out (90). Each pass then collects
about a week of sailings three months away, those sailings stay in the catalog as their dates
approach, and after roughly thirteen weekly passes the catalog covers today to about three
months ahead. The reach is the offset; reaching further on the same budget means a larger
offset and a longer fill.

**Several ticks each Monday, one run per scope.** The relay also throttles BASIC to roughly
ten requests a *minute*, separately from the monthly cap. One run that spent its whole weekly
allowance at once took a 429 on every scope after the eleventh request, and because scopes run
in fixed priority order, the same scopes lost out every week. So `cruise-sync-weekly` fires at
09:17, 09:20, 09:23 and 09:26 on Mondays, each run starts at most 8 requests
(`MAX_REQUESTS_PER_RUN` in `_shared/cruise/sync.ts`) and leaves the rest due, and sailing
scopes carry `min_interval_days = 6` so each runs once a week on whichever tick reaches it
first. A 429 does not stamp `last_run_at`: the scope stays due and the next tick retries it.

**`cursor` and `high_water_updated_at` are what make a budget of three requests a day
workable.** The provider's pagination is cursor-only (`starting_after` ← `next_cursor`; there
is no page or offset parameter), so a catalog pass that takes weeks of daily budget has to
resume where it stopped or it re-pays for pages it already has. `high_water_updated_at`
supports the incremental pass: the provider offers no "updated since" filter, but it does
offer `sort=updated_at:desc`, so a refresh reads newest-first and stops at the high-water
mark. As a side effect no single invocation comes near the 150-second Edge Function ceiling
that `Tech-Recommendations.md` §7 flags.

### 24.8 CruiseSyncRun

**Purpose:** One row per invocation of the sync — what it did, what it spent, how it ended.

**Phase:** P2

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | UUID v7 |
| `trigger` | `cruise_sync_trigger` enum | No | Internal | `cron` or `manual` |
| `status` | `cruise_sync_status` enum | No | Internal | Default `running` |
| `started_at` | `timestamptz` | No | Internal | — |
| `finished_at` | `timestamptz` | Yes | Internal | Null while running, or after a hard crash |
| `scopes_run` | `integer` | No | Internal | Default 0 |
| `requests_spent` | `integer` | No | Internal | Default 0 |
| `rows_upserted` | `integer` | No | Internal | Default 0 |
| `rows_archived` | `integer` | No | Internal | Default 0 |
| `quota_limit` | `integer` | Yes | Internal | As last reported by the relay |
| `quota_remaining` | `integer` | Yes | Internal | — |
| `quota_reset_seconds` | `integer` | Yes | Internal | — |
| `error_code` | `text` | Yes | Internal | **The cause, not the status.** One of `budget_exhausted`, `scope_failed`, `all_scopes_failed`, `spent_but_stored_nothing`, `run_threw`, or `stranded`. Until 20260930110000 it held `status` itself, duplicating the column beside it while the real reason sat inside `error_detail`'s prose |
| `error_detail` | `text` | Yes | Internal | Never contains the API key |
| `created_at` / `updated_at` | `timestamptz` | No | Public | — |

This is the operational record. It is deliberately *not* the audit trail: see §24.10.

**`finished_at` is null while running — and a row that STAYS that way is a defect, not a
state.** The CHECK permits it only for `status = 'running'`, which means a run abandoned
mid-flight is unreconcilable by construction. Two things now prevent that: `runSync` closes
the row on every exit path including a throw (it used to throw straight past `finishRun` on
a scope-read failure), and `cruise_sync_watchdog()` sweeps anything older than 30 minutes
that is still `running`, setting `error_code = 'stranded'`.

### 24.8a CruiseSyncDispatch

**Purpose:** One row per `cruise_sync_tick()` that actually dispatched an HTTP call. The
correlation key between a tick and its reply, and nothing more.

**Phase:** P2

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `request_id` | `bigint` | No | Internal | PK. The id `net.http_post` returned |
| `dispatched_at` | `timestamptz` | No | Internal | Default `now()` |

**Why it exists.** `net._http_response` carries `id, status_code, error_msg, timed_out,
created` and **no url**, and `net.http_request_queue` holds the url only while the request
is still pending. So after the fact there was no way to ask what the cruise-sync call came
back with. The tick has always returned the request id and nothing ever stored it, which is
half of why a 401 went unnoticed for weeks.

**Deliberately not a verdict log.** A raise rolls its own transaction back, so anything
`cruise_sync_watchdog()` wrote about a FAILURE would vanish — the one case worth recording.
The cron log is the record, and it is kept for 14 days (`cron_run_log_purge()`, daily); this
table only makes the reply findable. Rows older than 90
days are pruned on the watchdog's healthy path.

**Absence is the signal.** A tick that raised on a malformed secret, or no-opped because the
Vault is empty, writes nothing here. That gap is what the watchdog looks for first.

### 24.9 CruiseApiRequest

**Purpose:** One row per HTTP call to the provider. The quota ledger.

**Phase:** P2

**Separate from CruiseSyncRun because not every request belongs to a run.** A quote-time
detail refetch spends quota outside any sync, so `run_id` is nullable and the month-to-date
count has to come from this table, not from summing runs.

**Append-only**, so it carries `created_at` and no `updated_at` — the same posture as
`card_use_event` and `audit_event`.

| Field | Type | Nullable | Sensitivity | Notes |
|---|---|---|---|---|
| `id` | `uuid` | No | Public | UUID v7 |
| `run_id` | `uuid` | Yes | Internal | FK → CruiseSyncRun. Null for out-of-band calls |
| `provider` | `text` | No | Internal | Default `track_cruises` |
| `endpoint` | `cruise_sync_endpoint` enum | No | Internal | — |
| `path` | `text` | No | Internal | Request path only |
| `query` | `jsonb` | No | Internal | Default `{}`. **Sanitised — never the key** |
| `status_code` | `integer` | Yes | Internal | Null if the request never completed |
| `rows_returned` | `integer` | Yes | Internal | Detects a silent tier row-cap clamp |
| `duration_ms` | `integer` | Yes | Internal | — |
| `provider_request_id` | `text` | Yes | Internal | The provider's ULID, for support tickets |
| `quota_limit` | `integer` | Yes | Internal | `x-ratelimit-requests-limit` |
| `quota_remaining` | `integer` | Yes | Internal | `x-ratelimit-requests-remaining` |
| `quota_reset_seconds` | `integer` | Yes | Internal | `x-ratelimit-requests-reset` |
| `error_code` | `text` | Yes | Internal | — |
| `error_detail` | `text` | Yes | Internal | Never contains the API key |
| `created_at` | `timestamptz` | No | Public | — |

**Every request is logged before it is judged**, including failures and 429s, because a
rejected request has usually still been counted by the relay. A ledger that only recorded
successes would drift optimistic in exactly the situation where accuracy matters.

**The relay reports the truth, and it wins.** RapidAPI returns
`x-ratelimit-requests-limit` / `-remaining` / `-reset` on every response. When the header
says fewer requests remain than this ledger implies — quota spent from a second environment,
a manual `curl`, a colleague's test — the header is authoritative, the drift is recorded, and
the run stops. The local count is a pre-flight guard, not the source of truth.

**Indexes:** index on `(created_at DESC)` (the month-to-date ledger read); index on
`(run_id)`.

### 24.10 Access and audit posture for this domain

**RLS: enabled, and no policies.** Every table here follows the pattern all fifteen existing
migrations use — `ENABLE ROW LEVEL SECURITY` plus an explicit
`REVOKE ALL ... FROM anon, authenticated`, which is load-bearing rather than decorative
because `config.toml` sets `auto_expose_new_tables = true`. Writes are service-role only,
through the sync function.

**The public read path is deliberately not decided here.** The catalog exists to be read
anonymously eventually, and this schema would be the first table in the codebase to need
that: there are currently zero `TO anon` policies, and `20260907113546_revoke_write_grants.sql`
enforces the opposite. The two candidates are an `anon` SELECT policy gated on a published
flag — the `testimonial` / `itinerary.published_at` pattern, where the gate doubles as the
compliance review `Free-Travel-APIs.md` §10.1 wants before a synced page goes live — or a
service-role read from a Next.js server component, which is how `web/lib/onboarding/api.ts`
already talks to the backend. That choice belongs with the search work, not with the sync, and
until it is made nothing can read these tables unauthenticated.

**Decided by the search work: neither.** The public read is the `cruise-search` Edge Function,
on the service role, behind the shared caller token, so the tables keep zero anon exposure
(`supabase/tests/rls_cruise_catalog.sql` asserts it). Its filtering is
`public.cruise_sailing_search(needle, depart_from, depart_to, min_nights, max_nights,
max_rows)`, a `SECURITY INVOKER` SQL function executable by `service_role` alone. Every word
of the needle must appear, ignoring case and accents (`unaccent`, installed in the
`extensions` schema, so "Roatan" finds "Roatán"), in the sailing's title, a destination, its
line, its ship or a port of call; only upcoming, unarchived sailings come back, in departure
order. It returns whole `cruise_sailing` rows so PostgREST can embed the line and ship, which
means the Edge Function's explicit column list is still what keeps `lead_price_cents` and
`provider_payload` off the page. Behaviour is pinned in
`supabase/tests/search_cruise_sailings.sql`.

**Audit: one row per run, not one per sailing.** CLAUDE.md rule 3 names the sensitive tables
it governs — `payment_card`, `card_authorization`, `commission`, `client` — and none of these
are among them; `onboarding-step` already sets the precedent of deliberately writing no audit
row, with a comment saying why. A per-row trail here would also be actively harmful: it would
write thousands of `audit_event` rows per run through the non-atomic path
`_shared/audit.ts` documents at length. So the sync writes a single `cruise.synced` event per
run with counts in its metadata, and `cruise_sync_run` carries the detail.

**The actor is a machine.** §15.1 makes `audit_event.actor_user_id` nullable explicitly "for
system events", and `actor_role` alongside it. A sync job has no `platform_user` row, so both
are null — which is why `_shared/audit.ts` needs a system-actor entry point rather than
`writeAuditEvent(ctx, ...)`, whose `AuthContext` presumes a human.

**Nothing in this domain is in PCI scope.** No PAN, no Stripe token, no card FK. The prices
here are supplier fares for display and quoting, not amounts anyone is charged — BRD §10.5
forbids charging a client at all. The `audit-pci` skill should read this section and move on.

---

*Story-Tail Adventures — Making Travel an Adventure*
