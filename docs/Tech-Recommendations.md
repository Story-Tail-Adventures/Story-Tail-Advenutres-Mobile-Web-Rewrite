# Technology Recommendations
## Story-Tail Adventures — Web & Mobile CRM Platform

**Document Owner:** Gyasi Story
**Audience:** Internal — anyone selecting infrastructure or kicking off the build
**Version:** 1.0 — Draft
**Date:** May 14, 2026
**Companion Documents:** BRD, Screen Inventory, Data Model, Design System

---

## 1. Executive Summary

Four big infrastructure decisions remain after the BRD, Screen Inventory, Data Model, and Design System are written. This document makes a concrete recommendation on each, with sources for the research and an honest accounting of the tradeoffs.

**Top-line recommendations:**

1. **Frontend: Hybrid (Compose Multiplatform for mobile, Next.js/React for web).** Don't try to use Compose Multiplatform for Web yet — it's in Beta as of 2026 and still maturing. Get the shared business logic via the KMP module on both mobile and the Ktor backend; use React + Next.js for the web app where SEO, ecosystem maturity, and the hiring market all favor it. Revisit Compose-for-Web for Phase 2 or 3 once it stabilizes.

2. **Storage: Supabase as the BaaS, with Stripe handling all cardholder data.** Supabase is built on Postgres, which matches the data model exactly. It bundles auth, file storage, row-level security, and real-time subscriptions on top of standard SQL. It earned SOC 2 Type II and HIPAA in 2026. Firebase is the wrong fit — its core database (Firestore) is NoSQL, which would require rewriting the data model.

3. **PCI Compliance: Stripe Elements + tokenization keeps you in SAQ A.** Cardholder data never touches Supabase or the Ktor backend. You store only Stripe-issued tokens plus the non-sensitive metadata Stripe returns (brand, last 4, expiration). This is the simplest PCI self-assessment available, supported by Stripe's mature SDKs across Android (Kotlin), iOS (Swift), and JavaScript. PCI DSS 4.0.1 is the current standard.

> **Amended 2026-10-16, no Stripe and no card data.** Points 2 and 3 are superseded. Stripe has
> left the stack and the app holds no cardholder data at all, which puts it outside PCI scope.
> Clients pay suppliers through pay links on payment milestones. See §4 and BRD §10.

4. **Claude Code workflow: Bootstrap with `/init`, lean on `CLAUDE.md` + Skills, ship one Phase 1 screen end-to-end before broadening.** Commit the `.claude/` directory to source control so the team and contractors share the same vocabulary.

The rest of this document walks through each decision in detail.

---

## 2. Frontend Architecture — KMP Everywhere vs. Hybrid

### 2.1 The Question

The BRD's Section 15 recommended Kotlin Multiplatform as the architectural backbone. The remaining question: **how far do you take it for the web app?**

Three credible options:

- **Option A — KMP everywhere.** Compose Multiplatform compiles to Android, iOS, and web (via Kotlin/Wasm). One UI codebase, one team, one source of truth for screens. Maximum code sharing.
- **Option B — KMP for mobile, React for web (Hybrid).** Compose Multiplatform on Android and iOS. Next.js + React + TypeScript for the web. Both consume the same Ktor backend and the same KMP shared domain models, but the web has its own UI layer.
- **Option C — KMP for shared logic only, native UI everywhere.** KMP shared module for domain types and business rules. Jetpack Compose for Android, SwiftUI for iOS, React for web. Three UI codebases, maximum native feel.

### 2.2 What Changed in 2026 (Research)

The Compose-for-Web story is meaningfully better than it was at the BRD's writing in early 2026, but it is not yet at parity with Compose for Android and iOS.

Per JetBrains, [Compose Multiplatform for Web](https://lp.jetbrains.com/cmp-for-web/) is currently classified as **Beta** rather than stable. The blog post [Present and Future of Kotlin for Web](https://blog.jetbrains.com/kotlin/2025/05/present-and-future-kotlin-for-web/) (May 2025) and the [Kotlin/Wasm Get Started guide](https://kotlinlang.org/docs/wasm-get-started.html) frame it as "production-ready for early adopters" with real apps shipping (Kotlin Playground, KotlinConf, Rijksmuseum). All major browsers — including Safari — now support WebAssembly Garbage Collection (WasmGC) as of December 2024, removing the largest deployment blocker. JetBrains benchmarks show Kotlin/Wasm Compose runs roughly **3× faster than Kotlin/JS** in UI-sharing scenarios.

The Wasm story is real but still has practical caveats:

- **SEO is hard.** Wasm-rendered pages don't server-side-render trivially. The public marketing surface and self-guided search results need to be indexable by search engines — Phase 2 of the BRD depends on this for lead generation. Next.js does SSR/SSG out of the box.
- **The hiring market is thinner.** Kotlin developers are common; Compose-Multiplatform-for-Web specialists are not.
- **Tooling maturity.** Devtools, debugging, build performance, and the React ecosystem (component libraries, state management, design tools) are years ahead of Compose for Web.
- **Beta means changes.** Beta software changes. A breaking API change in mid-project is a risk that's easier to avoid by sticking with mature tools for the web layer.

### 2.3 Recommendation — Option B (Hybrid, committed)

For Story-Tail Adventures specifically:

| Surface | Technology | Why |
|---|---|---|
| Android app | Compose Multiplatform | Stable, fast, native feel. KMP-native. |
| iOS app | Compose Multiplatform + SwiftUI interop where helpful | Stable, native-feeling. |
| Authenticated web portal (client + agent) | Next.js + React + TypeScript | Mature, ecosystem-rich, deeply tooled, hiring-friendly. |
| Public marketing-adjacent pages (Section 2.0 + 2.3 of the Screen Inventory) | Next.js with SSR/SSG | SEO-essential. Same Next.js codebase as the authenticated portal. |
| Shared business logic, domain models, API clients | KMP `shared/` module compiled to JVM (backend + Android) and Kotlin/Native (iOS). **Not** compiled to web. | Mobile + backend share Kotlin; web is its own TypeScript codebase. |
| Web ↔ Backend integration | REST/JSON over HTTPS. TypeScript types codegen'd from Kotlin domain types via OpenAPI export. | One source of truth for the API contract without forcing the web app to consume Kotlin. |
| Backend | Ktor on JVM | Same Kotlin code that compiles into the shared module. |

This is the architecture the BRD now commits to in Section 15.1.

> **Amended 2026-11-06, Go for the web app and the backend.** The two web rows above (Next.js)
> and the backend row (already replaced by Edge Functions in §3.3) are superseded by
> `docs/GO-MIGRATION.md`: one Go service on Render serves the web pages as server-rendered HTML
> (plain HTML files filled in with htmlx, read-only) and answers the API the mobile apps call,
> at the same `/functions/v1/{name}` addresses. The mobile rows do not change. Public pages stay
> server-rendered and crawlable, so the SEO reason for Next.js is still met. Until each area
> moves, the Next.js app and its Edge Functions are what runs.

**The cost of this choice:** two UI implementations rather than one. The shared module mitigates most of the duplication risk by holding all the domain rules, validation, status transitions, and API clients on the mobile + backend side. Web duplicates those rules in TypeScript — but the type codegen pipeline keeps them in lockstep with the Kotlin source of truth (a CI step regenerates TS types whenever the API surface changes, and breaks the build if the React app drifts).

**Compose-for-Web — explicitly out of scope.** As of 2026, Compose Multiplatform for Web is in Beta and not at parity with Compose for Android/iOS. Even if it reaches Stable in a future release, migrating away from Next.js + React would not be a meaningful win for this project — the public SEO surface alone justifies Next.js, the React ecosystem covers everything needed, and the hiring market is far larger. We are not waiting for or planning toward a future Compose-for-Web migration.

### 2.3.1 Styling migration: MUI v9 (done)

> **Amended 2026-11-06.** MUI stays the styling for the Next.js app until each screen moves to
> Go. The Go web app styles with plain CSS built on the same `tokens.css` contract
> (Design-System §12.4) and one component stylesheet (`docs/GO-MIGRATION.md` §4.8). MUI, the
> lockstep check and the CSS layer check leave with Next.js in Phase 6.

`web/` used to style with Tailwind CSS v4 on top of the design token contract described in Design-System.md §12.2 (`tokens.css` custom properties + typed `design-tokens.ts`). Gyasi decided the styling system for the web app is **MUI (Material UI) v9**, replacing Tailwind entirely. Decided 2026-09-29. Step 1 (the design source) shipped 2026-10-01 as PR #83. Step 2 (`web/`) was built 2026-10-01 to 2026-10-03 as seven stacked PRs, the last of which removed Tailwind; see "Step 2 in `web/`" below.

This is a natural fit rather than a clash: the Design System's color tokens (§4) are already Material-3-based, so an MUI theme can consume the same token values instead of introducing a parallel design language.

**Order matters — do these in sequence, not in parallel:**

1. **Design source first.** Update the canonical design source (the Claude Design project linked in this doc's header and CLAUDE.md, plus its local mirror `design/source-prototype/`) so screens are built with MUI components and theming. Use the existing `sync-design-handoff` skill to pull the updated screens down once the design side is done.
2. **Then implement in `web/`.** Only after the design source reflects MUI should the codebase migration start: introduce an MUI `ThemeProvider` driven by the existing design tokens, replace Tailwind utility classes with MUI components/`sx`/styled APIs screen by screen, and remove the `tailwindcss` / `@tailwindcss/postcss` dependencies once no Tailwind classes remain.

Don't start step 2 before step 1 is done — building MUI screens in code against a Tailwind-era design source just means redoing the work once the design catches up.

**Version: `@mui/material` 9.4.0** (v9 went stable 2026-04-07). It supports React 17–19, and `web/` is on React 19.2.4. `web/` pins the same exact versions, and `.github/scripts/check_mui_lockstep.py` fails CI if `web/` and `design/mui-vendor/` ever differ.

**How the design source loads MUI (step 1).** The prototype is Babel-standalone JSX loaded with plain `<script>` tags, and MUI has shipped no UMD build since v6 (React 19 has none either). So `design/mui-vendor/` is a small build-only package that bundles both with esbuild into `design/source-prototype/shared/vendor/`:

- `react.js` sets `window.React` / `window.ReactDOM` (React 19.2.4, the same version as `web/`).
- `mui/mui-core.js`, `mui-controls.js` and `mui-overlays.js` are ES-module entries that merge into `window.MUI`. They share one chunk of emotion + `@mui/system`. Two copies would mean two theme contexts and unthemed components.
- Every output file must stay under 256 KiB, the `DesignSync get_file` cap, and `build.mjs` fails if one doesn't. Import components by deep path (`@mui/material/Button`), not from the barrel. The barrel collapses everything into one 480 KiB chunk.
- To add a component: add it to an entry file, then `cd design/mui-vendor && npm install && npm run build`. Push the whole `shared/vendor/` folder, because chunk names are content hashes.

The theme lives in `design/source-prototype/shared/mui-theme.jsx` (`StaMuiThemes`, `StaMuiScheme`). MUI versions of the app shell and shared parts live in `shared/mui-kit.jsx`. Step 2 should port that theme to `web/` rather than design a new one.

**Scope of step 1:** web artboards only. Phone artboards (`screens/*-mobile.jsx`, §2.7) keep the legacy CSS-variable styling, because the Compose app implements Material 3 natively and can't use MUI.

**Step 2 in `web/` (2026-10-01 to 2026-10-03).** Gyasi's calls: ship it as seven PRs by surface, each stacked on the last (foundation → app shells → public §2.0 → auth and onboarding §2.1 → client app → agent app → remove Tailwind), with Tailwind and MUI side by side until the last one; use MUI components everywhere, including where native `<dialog>`, `<details>` and `popover` worked without JavaScript; match the artboards' look but keep each page's existing web layout and behavior. Only screens already built are converted, and no copy changes.

How the foundation (PR 1) fits MUI into this app:

- **One theme, CSS variables, our class.** `web/lib/mui/theme.ts` is a single `createTheme` with `cssVariables: { colorSchemeSelector: ".scheme-%s" }` and light/dark `colorSchemes`, ported from the prototype's `mui-theme.jsx`. MUI emits light on `:root` and dark on `.scheme-dark`, so the existing pre-paint `ThemeScript` keeps owning the scheme and server HTML does not depend on it. `components/mui/MuiRegistry.tsx` turns off MUI's own storage and `<html>` class handling (`storageManager`, `storageWindow`, `colorSchemeNode` all `null`). The prototype's two-theme pattern is NOT used in `web/`, because it would pick the scheme at render time and flash.
- **Next.js integration.** `AppRouterCacheProvider` from `@mui/material-nextjs/v16-appRouter`, with `enableCssLayer`. Every emotion rule goes into `@layer mui`. During the coexistence `app/globals.css` opened with `@layer theme, base, mui, components, utilities;`, so Tailwind's preflight sat below MUI while the legacy CSS and Tailwind utilities still sat above it. Since PR 7 it is `@layer base, mui, components;`: the element reset below MUI, the remaining plain CSS above it.
- **Server Components.** All pages and layouts stay Server Components. They render MUI with serializable props only (plain `sx`, strings, `component={NextLink}`); anything needing a callback or `styled()` is a `"use client"` file. Rules in `web/AGENTS.md`.
- **Tokens.** `web/lib/mui/tokens.ts` holds the values as pure data; `lib/mui/tokens.test.ts` parses `design/web-tokens/tokens.css`, `web/styles/tokens.css` and the prototype's `.chip-status` rules and fails on drift. Breakpoints keep Tailwind's (640 / 768 / 1024 / 1200 `web` / 1280).
- **Removing Tailwind (PR 7).** `tailwindcss`, `@tailwindcss/postcss` and `postcss.config.mjs` are gone, and so are the `@theme` / `@custom-variant` / `@utility` blocks and the legacy `.btn` / `.card` / `.chip` / `.input` CSS. Tailwind's preflight stays, vendored as `web/styles/reset.css`, rather than swapped for MUI's `CssBaseline`: every converted screen was built on it and relies on its margin, list and heading resets, which `CssBaseline` does not do. `web/test/class-allowlist.test.ts` checks every className against the classes the remaining CSS defines, so a leftover utility fails CI instead of silently styling nothing.
- **Icons** stay ours: `components/ui/Icon` wraps the same stroke paths in `SvgIcon`. No `@mui/icons-material` and no `@mui/x-date-pickers` (a new SDK needs a security review); eslint blocks both.

**Use the official MUI MCP server once the migration starts.** MUI publishes an MCP server ([mui.com/material-ui/getting-started/mcp](https://mui.com/material-ui/getting-started/mcp/)) that connects an AI coding assistant directly to official Material UI docs and code examples, so answers quote real sources instead of hallucinating APIs or component names. It runs locally over stdio via `npx -y @mui/mcp@latest` and has a documented setup for Claude Code specifically (as well as VS Code, Cursor, Windsurf, JetBrains, Zed). It is registered in the project's `.mcp.json` as `mui-mcp` (added with step 2's foundation PR); Claude Code asks once to enable a project-scoped server.

See Design-System.md §12.2 for the corresponding note on the "what" of this target.

### 2.4 What Option A Would Need to Become Compelling

Three things would tip the recommendation toward all-KMP:

1. Compose Multiplatform for Web reaching **General Availability** with a stable API and a 1-year deprecation policy.
2. Server-side rendering / pre-rendering for the public pages, either via the framework itself or a clean integration with a Wasm-rendering edge worker.
3. A `compose-html` style component library at parity with shadcn/ui or Material-UI for React, including a11y, theming, animations, and form patterns.

None of these are met in 2026. The first is closest.

---

## 3. Storage — Supabase vs. Firebase (and Alternatives)

### 3.1 The Question

The BRD's Section 12 specified Postgres as the primary store and recommended Auth0 or Clerk for authentication, plus S3/R2 for file storage. The question is whether to:

- **Use a BaaS (Backend-as-a-Service)** like Supabase or Firebase that bundles database + auth + storage + real-time into one platform, or
- **Self-assemble** the pieces: managed Postgres + separate auth provider + separate object storage + everything wired together via the Ktor backend.

### 3.2 What Changed in 2026 (Research)

The most consequential research finding: **[Supabase achieved SOC 2 Type II and HIPAA compliance in February 2026](https://tech-insider.org/supabase-vs-firebase-2026/)**. That closes the enterprise compliance gap that previously made Firebase a safer choice for security-sensitive applications.

Comparing the two on the dimensions that matter for Story-Tail Adventures:

| Dimension | Supabase | Firebase | Winner for Story-Tail |
|---|---|---|---|
| Primary database | PostgreSQL | Firestore (NoSQL) | **Supabase** — matches Data Model exactly |
| Auth | Built-in (email, social, MFA, magic link) | Built-in (Firebase Auth) | Tie |
| File storage | Supabase Storage (S3-compatible) | Cloud Storage | Tie |
| Real-time | Postgres logical replication → WebSocket | Firestore listeners | Tie functionally; Supabase has more control |
| Row-level security | Postgres RLS — battle-tested | Firestore Rules — proprietary DSL | **Supabase** — RLS is well-understood |
| Compliance | SOC 2 Type II, HIPAA (Feb 2026) | SOC 2, ISO 27001 | Tie — both adequate |
| Self-host option | Yes (open source) | No | **Supabase** — option for data residency |
| Pricing predictability | Flat tiered | Pay-per-operation can spike | **Supabase** |
| Ecosystem for Kotlin/JVM | First-class JDBC + REST + Kotlin SDK | JS-heavy; Kotlin SDK exists but less polished | **Supabase** |

Per [the Bytebase comparison](https://www.bytebase.com/blog/supabase-vs-firebase/) and [Tech-Insider's 8-test comparison](https://tech-insider.org/supabase-vs-firebase-2026/), **Supabase is the better fit for new relational projects in 2026**.

### 3.3 Recommendation — Supabase as the Entire Backend Platform

Use Supabase as the BaaS *and* the backend platform — including Supabase Edge Functions (Deno + TypeScript serverless) instead of a separate Ktor server. This consolidates the backend onto a single platform and removes the need to run and maintain a separate Kotlin service.

**The full Supabase footprint used:**

| Story-Tail concern | Supabase service |
|---|---|
| Primary database | Supabase Postgres (HA, encrypted at rest, daily backups) |
| Authentication | Supabase Auth — signin/signup, MFA (TOTP and SMS), magic links, social (Google only; Sign in with Apple ruled out 2026-12-23), password reset |
| File storage | Supabase Storage (replaces S3/R2 recommendation for documents) |
| Real-time (Section 2.6 Messaging) | Supabase Realtime (Postgres logical replication → WebSocket) |
| Application backend | Supabase Edge Functions (Deno + TypeScript) for ~~Stripe API calls~~ (none since 2026-10-16), travel API integrations, audit middleware, webhook handlers, complex business logic |
| Database auto-API | PostgREST (Supabase generates a REST API from the schema) — used for simple reads where RLS makes direct client access safe |
| Audit events (Data Model §15) | Standard Postgres table; writes happen from Edge Functions on every sensitive action |
| Migrations + type generation | Supabase CLI (`supabase db push`, `supabase gen types typescript`) |

**Why Edge Functions instead of Ktor:** Edge Functions are the right tool for Story-Tail's server-side surface area (Stripe, travel APIs, webhooks, audit middleware). They remove an entire hosting tier (no Fly.io / Cloud Run for a Kotlin service), keep the backend in the same TypeScript ecosystem as the Next.js web app (shared types end-to-end without codegen between Kotlin and TS for the web side), and run free up to 500K invocations/month — comfortably MVP-sized for years. The KMP code-sharing benefit is preserved where it matters: between Android and iOS in the mobile module.

> **Amended 2026-11-06.** The backend half of this choice is reversed: the Edge Functions move
> into the same Go service as the web pages (`docs/GO-MIGRATION.md`, ruling 8). Everything else
> in this section stands. Supabase is still the database, auth, storage, pg_cron and migrations
> platform; it is still not a Kotlin service; it is still one host, since the Go service on
> Render replaces the Next.js service that would have run there anyway. The reason that changed
> is the web side: once the web app is Go, keeping the backend in Deno would split the server
> across two languages and two hosts, where today's rules (`_shared`) and the pages that use
> them can share one codebase and run in process.

**Don't expose the database directly to mobile/web clients for sensitive operations.** Reads of own data (a client viewing their own trips) can go directly through Supabase JS SDK with RLS for enforcement. Anything touching Stripe tokens, audit events, commission edits, or travel-API keys goes through Edge Functions — they hold the `service_role` key, do the privileged work, and return only what the client should see.

**What Edge Functions do that Ktor would have done:**

- `stripe-setup-intent` — creates a SetupIntent for collecting a new card.
- `stripe-vault-forward` — for API suppliers; calls Stripe's Vault and Forward API.
- `stripe-reveal-pan` — audited, MFA-gated PAN reveal for portal suppliers.
- `commission-import` — parses Inteletravel CSV imports, runs reconciliation.
- `travel-api-proxy/{amadeus,hotelbeds,viator,widgety}` — proxies travel API calls so the keys stay server-side.
- `webhooks/stripe` — handles Stripe webhooks (card validation events, etc.).
- `audit-middleware` (shared helper) — every mutating Edge Function calls into this to write an AuditEvent.

> **Amended 2026-10-16, no Stripe functions.** `stripe-setup-intent`, `stripe-vault-forward`,
> `stripe-reveal-pan` and `webhooks/stripe` will not be built. Stripe has left the stack, and
> Stripe cannot reveal a stored card number anyway (§4). The mentions of Stripe and Stripe
> tokens elsewhere in this section are out of date. Pay-link writes and paid marks go through
> the same audit middleware.

### 3.4 What About Self-Assembled?

Self-assembled (managed Postgres on Neon or RDS + Clerk + S3 + custom Ktor) is also a valid path. It's marginally more expensive in operational time and slightly cheaper at the very high end. For a single-advisor business growing to a small team, Supabase wins on simplicity. Revisit if scale ever reaches 100+ advisors.

### 3.5 What About Firebase?

Firebase is the wrong tool for this project. Firestore is NoSQL, the Data Model is relational, and the rewrite cost is high. Firebase Auth and Cloud Storage are fine in isolation but you'd lose the cohesion of a single BaaS. Skip it.

---

## 4. PCI Compliance for Card Storage

> **Amended 2026-10-16, the app never holds a card.** Sections 4.1 to 4.10 below record the old
> Stripe plan. They are superseded except where a note under a heading says what still holds.
> Do not build from them. Gyasi ruled on 2026-10-16 that the platform holds **no cardholder
> data at all**: no vault, no Stripe, no tokenization, no PAN reveal. That puts it outside PCI
> scope, which is stronger than SAQ A. Clients pay suppliers through pay links on payment
> milestones (BRD §10).
>
> **Facts checked on 2026-10-16:**
>
> - **Stripe has no reveal.** Stripe never returns the full number of a stored card. Its API and
>   Dashboard give only brand, last 4 and a fingerprint. So the Reveal Card Number screen
>   (Screen Inventory 3.6.4) "via Stripe's API" in §4.6 and §4.8 could never have worked.
> - **Vault and Forward is narrow.** It only POSTs a stored card to an API endpoint Stripe has
>   approved. Expedia's `api.ean.com` is the only travel supplier on Stripe's list. Each new
>   endpoint needs Stripe support to approve it, and it never shows a number to a person, so
>   it cannot help with portal suppliers.
>   Source: https://docs.stripe.com/payments/vault-and-forward
> - **Vaults that show a number to a person cost real money.** PCI Vault is about $127 a month
>   plus per-call fees. VGS, Basis Theory and Evervault (live plan) are about $995 to $1,000 a
>   month. The business cannot carry that.
>   Sources: https://pcivault.io/ , https://evervault.com/pricing ,
>   https://www.capterra.com/p/195135/VGS-Platform/
> - **Travefy and TravelJoy do show the number** (Travefy for 60 seconds), but they carry the
>   PCI cost themselves inside their subscription.
>   Source: https://intercom.help/travefy/en/articles/6741876-viewing-credit-card-information
> - Production held zero rows in `payment_card`, `card_authorization`, `authorization_request`
>   and `card_use_event` on 2026-10-16, so dropping those tables loses no data.
>
> **What still holds from this section:** the hard rules in §4.6 (now stricter: never accept,
> store, log or display a card number anywhere) and the case against building our own vault in
> §4.9.

### 4.1 The Question

> **Superseded 2026-10-16.** No Stripe, no tokens. See the amendment under §4.

The BRD's Section 10 already established the operating model: Story-Tail Adventures is **not the merchant of record**, never charges clients directly, uses Stripe for tokenization, and stores only opaque tokens. The remaining questions:

- What PCI level / self-assessment applies?
- What does the Ktor backend need to do to stay compliant?
- Which hosting providers / managed services support this best?

### 4.2 PCI DSS 4.0.1 — The Current Standard (Research)

Per [Strictly Zero's PCI 2026 checklist](https://strictlyzero.com/announcements/payments-announcements/pci-compliance-checklist-2026-the-merchants-guide-to-dss-4-0-1/) and the [PCI Security Standards Council documents](https://www.pcisecuritystandards.org/document_library/), the current standard as of 2026 is **PCI DSS 4.0.1**. It is "the definitive global benchmark for securing cardholder data" and is enforced contractually by Visa, Mastercard, Amex, and Discover.

The standard defines **four merchant levels** by annual transaction volume:

| Level | Volume | Scope |
|---|---|---|
| 1 | 6M+ Visa transactions/year | Full annual on-site audit by a QSA |
| 2 | 1M–6M | SAQ + on-site review |
| 3 | 20K–1M (e-commerce) | SAQ A or SAQ A-EP |
| 4 | <20K | SAQ A annually |

Story-Tail Adventures is clearly **Level 4** by volume — and because tokenization is fully outsourced to Stripe, the applicable SAQ is **SAQ A** (the lightest).

### 4.3 What Qualifies for SAQ A With Stripe

> **Superseded 2026-10-16.** No Stripe integration will be built, and the screens named below
> (2.4.2 Add Card) are retired.

Per [Stripe's PCI guide](https://stripe.com/guides/pci-compliance), the merchant qualifies for SAQ A when **all cardholder data handling is outsourced to a validated third party**. Three accepted Stripe integration patterns:

- **Stripe Checkout** (Stripe-hosted payment page) — easiest, SAQ A eligible
- **Stripe Elements** (embedded fields that talk directly to Stripe — never to your server) — SAQ A eligible
- **Stripe Mobile SDKs** (Android/iOS native) — SAQ A eligible

All three keep cardholder data off your servers entirely. Stripe returns a token (the `PaymentMethod` ID) plus non-sensitive metadata (brand, last 4, expiration).

The Design System and Data Model already specify Stripe Elements for the web (Section 2.4.2 Add Card Screen) and the Stripe mobile SDKs for native (per BRD §15.1, via `expect/actual` in the KMP shared module). This puts the platform squarely in **SAQ A territory**.

### 4.4 SAQ A Requirements — What You Actually Have to Do

> **Superseded 2026-10-16.** With no cardholder data the platform needs no SAQ A, no AOC and no
> ASV scans for PCI. TLS, agent MFA, role-based access and audit logging stay, for their own
> sake.

Per [PCI Policy Portal](https://pcipolicyportal.com/white-papers/need-pci-compliance-stripe-question-answer/) and the [Stripe PCI Guide](https://stripe.com/guides/pci-compliance):

SAQ A is roughly 22 questions across 9 control areas. The substantive controls applicable when Stripe handles all cardholder data:

| Control area | What it means for Story-Tail |
|---|---|
| Network security | TLS 1.2+ on every endpoint, including admin |
| Access control | Strong passwords; MFA required for agents; role-based access on the backend |
| Vulnerability management | Quarterly external vulnerability scan by an Approved Scanning Vendor (ASV); patch software regularly |
| Logging & monitoring | Audit log of access to systems handling tokens (covered by Data Model §15 AuditEvent) |
| Security policy | A written information security policy reviewed annually |
| Vendor management | Track that Stripe (and any other PCI-relevant vendor) maintains its own compliance |
| Incident response | Documented plan for what to do if a card-data leak is suspected |

Notably **not required** at SAQ A level (because Stripe is doing them):

- Encrypting cardholder data at rest (you don't have any)
- Network segmentation (your environment doesn't process card data)
- Annual penetration testing (Level 4 SAQ A is exempt)
- Hardware security module (HSM) deployment

**Self-attestation cadence:** Annually, sign a SAQ A and an Attestation of Compliance (AOC). Stripe provides templates and walks merchants through the process.

### 4.5 Backend Hosting — Which Providers Support PCI Best?

Story-Tail's Ktor backend never sees a card number, but it's still good practice to host on infrastructure that meets enterprise security standards. All major cloud providers maintain PCI Level 1 service provider status:

| Provider | PCI level | Suitable for Ktor? | Notes |
|---|---|---|---|
| **Supabase** (recommended) | SOC 2 Type II, HIPAA, hosted on AWS | Yes via REST/RPC; can run Ktor in front | Already chosen for DB/auth/storage |
| **AWS** (ECS, App Runner, Fargate) | PCI Level 1 Service Provider | Yes | Most enterprise. Most complex setup. |
| **Google Cloud Run** | PCI Level 1 | Yes | Clean container deploy story |
| **Fly.io** | SOC 2 Type II | Yes | Excellent developer experience; multi-region edge |
| **Render** | SOC 2 | Yes | Heroku-like simplicity |
| **Cloudflare Workers** | PCI Level 1 | Limited — Workers don't support JVM | Not suitable for Ktor on JVM |
| **DigitalOcean App Platform** | PCI DSS not service-provider certified | Caution | Not recommended for the production backend |

**Recommendation:** Run the Ktor backend on **Fly.io** or **Google Cloud Run** for MVP. Both have SOC 2 attestations, support JVM containers cleanly, and have predictable pricing at this scale. Fly.io has the edge in developer experience and Postgres-adjacency (their managed Postgres lives next to the Workers); Cloud Run wins if you're already in the Google ecosystem.

Move to **AWS App Runner or ECS** later if scale or enterprise requirements demand it. The Ktor app is portable — it's a Docker container — so this swap is straightforward.

### 4.6 The Hard Rules — Things That Would Break PCI Compliance

> **Amended 2026-10-16, the rules get stricter.** The three rules below still hold, and now
> cover every path: the app never accepts, stores, logs or displays a card number anywhere,
> and never sends one to Stripe or any vault either, because there is no card form at all. The
> last paragraph (Reveal Card Number "via Stripe's API") is false: Stripe has no reveal, and
> screen 3.6.4 is removed. New rule for pay links: `https://` only, advisor-written only, and
> every add, change or removal writes an `audit_event` row.

Three implementation decisions would push the platform out of SAQ A and into a much heavier compliance burden. **None of these are allowed:**

1. **Storing the card PAN anywhere on your infrastructure**, including encrypted columns or "we'll encrypt it ourselves." If the raw PAN ever touches your server, you're a Level 3 or 4 SAQ D merchant — a 300+ question questionnaire, full pen-testing, network segmentation, the works.

2. **Receiving the PAN in any API call to your backend.** The mobile and web apps must send card data directly to Stripe (via Elements or the Mobile SDK). Your backend receives only the token.

3. **Logging or caching the PAN even briefly** — including in stack traces, monitoring breadcrumbs, debug logs. Sentry and similar observability tools should be configured with scrubbing rules to redact anything that looks like a 16-digit card number from payloads.

The Reveal Card Number screen (Screen Inventory 3.6.4) is the one place the platform retrieves a PAN — and it does so via Stripe's API, displays it briefly to the agent, never persists it server-side, and audits every reveal. That flow stays SAQ-A-compliant because the retrieval is just-in-time and the value never lands in your database or logs.

### 4.7 The Two Supplier Realities — Vault and Forward vs. Reveal

> **Superseded 2026-10-16.** Neither path will be built. Vault and Forward only reaches
> Stripe-approved API endpoints, and Stripe has no reveal. `Supplier.payment_method_kind` and
> `payment_api_endpoint` are deferred (nothing writes them). Vault and Forward for API
> suppliers in P3 would need a new decision.

Story-Tail Adventures' suppliers fall into two categories that drive different Stripe patterns. The platform must accommodate both.

**API suppliers** (Expedia via Stripe's supported `api.ean.com` endpoint, hotels via Hotelbeds, some cruise lines via Odysseus/Revelex) accept charges through API endpoints. For these, the platform uses **Stripe's Vault and Forward API** — a `ForwardingRequest` tells Stripe which stored PaymentMethod to use, which URL to POST to, and which body fields to replace with card data. Stripe substitutes the card details on the way out; the card never touches Story-Tail's servers. This is the clean, SAQ-A-preserving path.

**Portal suppliers** (Sandals' TA Portal, Royal Caribbean's CruisingPower, most all-inclusive resort booking systems) require the agent to enter card details into a web form by hand. Stripe Vault and Forward cannot help here because there is no API endpoint to forward to. The agent must either (a) trigger a brief, audited reveal of the PAN from Stripe to copy into the supplier portal, or (b) use a third-party vault designed for the reveal flow (Spreedly is the travel-industry specialist).

The Supplier entity (Data Model §8.1) tracks `payment_method_kind` per supplier so the agent UI picks the right flow automatically.

### 4.8 Spreedly — When to Add a Second Vault

> **Superseded 2026-10-16.** No second vault, and no first one. "Stripe's reveal mechanism"
> below does not exist. A vault that can show a number to a person costs about $127 to $1,000
> a month (see the amendment under §4), which is why the platform holds no cards.

Spreedly's Payment Method Distribution is purpose-built for the portal-supplier reveal flow. They explicitly target the travel industry — [their "Travel Platform's Dilemma" blog](https://www.spreedly.com/blog/a-travel-platform-s-dilemma) is essentially this exact scenario. Spreedly's reveal API is designed to let an agent temporarily view stored card data to enter on a supplier portal, with full audit trail and compliance posture optimized for it.

**The tradeoff:** Spreedly adds a vendor and a per-transaction cost (~$50–$500/month at small volume). For a single-advisor business at MVP, the cost is more than zero but not huge.

**Recommendation:** Start with Stripe-only at MVP. Use Stripe's reveal mechanism (via the audited Reveal Card Number flow on Screen Inventory 3.6.4) for portal suppliers. Migrate to Spreedly in Phase 2 if (a) portal supplier volume becomes high, (b) PCI scope creep becomes a real concern at audit time, or (c) the operational complexity of managing reveals via Stripe outweighs the cost of a specialist vault.

The Data Model and BRD are written to support both — switching from Stripe-only reveal to Spreedly is a backend change without schema changes.

### 4.9 Why Not Build Our Own Vault

> **Amended 2026-10-16.** The conclusion still holds: never build our own vault. The parts
> about using Stripe as the vault are superseded, since the platform now holds no cards at all.

Some teams reach this point and ask whether it's cheaper to build the vault themselves rather than depend on Stripe. The answer is no, and the cost differential is much larger than it appears.

**Stripe tokenization is $0/month for our model.** Stripe charges only on transactions processed *through* Stripe. For pure vault use (collect a card, store the token, reveal or forward for supplier use), Stripe does not charge. No monthly minimum, no setup fee, no card-on-file fee. The "paid solution" framing doesn't apply here — Stripe is already the free option.

**Self-hosting moves the platform from SAQ A to SAQ D.** This is the most consequential consequence and the one most easily missed. The moment Story-Tail stores cardholder data on its own infrastructure (even with strong encryption), PCI DSS requires a full Report on Compliance via a Qualified Security Assessor — not a self-assessment.

Realistic SAQ D operational cost for a small business in 2026:

| Item | Annual cost |
|---|---|
| QSA (Qualified Security Assessor) audit | $30,000–$100,000 |
| Annual penetration test by credentialed firm | $10,000–$30,000 |
| Quarterly external vulnerability scans (ASV) | $1,000–$5,000 |
| Hardware Security Module (CloudHSM or equivalent) — 2 for HA | $13,000–$26,000 |
| Cyber liability insurance (rates spike for card data) | $5,000–$20,000 |
| Engineering time to build (1–2 person-years one-time) | $100,000–$300,000 |
| Ongoing security maintenance, monitoring, incident response | 0.25–0.5 FTE |
| **Total ongoing annual** | **$60,000–$180,000** |

Compare this to Story-Tail's recommended stack (Section 4.7) running at roughly $50–$150/month all-in. Self-hosting the vault would multiply the operating cost by 400–1,200×.

**Open-source vaults don't escape this.** Self-hosting Hyperswitch, PCI Vault, or a custom Postgres-with-pgcrypto solution doesn't reduce the PCI burden. The burden is about what cardholder data does in your environment, not whose code processes it. You still need the QSA audit, the HSM, the pen test, the segmentation, all of it.

**The risk asymmetry is severe.** A breach scenario for a self-hosted vault: $5K–$100K in card network fines per occurrence, $5K–$500K in card brand assessment fees, $25K–$200K in mandatory forensic investigation, $10–$30 per affected client in credit monitoring, plus open-ended class-action lawsuit exposure. A single PAN leak is potentially business-ending for an independent advisor.

**Recommendation:** Use Stripe for the card vault. It is the free option for this use case, not a paid one. The single largest cost lever for keeping vendor spend low is in the auth and storage layers (using Supabase rather than Auth0 + Clerk + S3 + RDS) — not in the vault. See Section 6 for the minimum-vendor stack.

### 4.10 Recommended Vendor Stack — PCI View

> **Superseded 2026-10-16.** The card rows (Stripe, Spreedly, Stripe's PCI portal) and the ASV
> row no longer apply. No vendor holds card data for us. The rest of the stack is unchanged.

| Concern | Vendor | Role |
|---|---|---|
| Card tokenization | Stripe | Holds the actual card data (SetupIntent + Vault and Forward) |
| Card reveal for portal suppliers | Stripe (MVP) → consider Spreedly in Phase 2 | Audited PAN reveal for manual entry on supplier portals |
| Backend hosting | Fly.io or Google Cloud Run | SOC 2 Type II attested |
| Database | Supabase Postgres | SOC 2 Type II + HIPAA |
| File storage | Supabase Storage | Same compliance posture |
| Email | Postmark or Resend | Transactional; never carries card data |
| Observability | Sentry with PAN-scrubbing rules | Errors and traces; payload redaction |
| Vulnerability scanning | Approved Scanning Vendor (ASV) — Trustwave, SecurityMetrics, Qualys | Quarterly external scans |
| Compliance attestation | Stripe's PCI portal | Annual SAQ A self-assessment |

---

## 5. Getting Started with Claude Code

### 5.1 The Question

Once the stack is chosen, how do you actually start building it efficiently with Claude Code, especially given the documentation already produced (BRD, Screen Inventory, Data Model, Design System)?

### 5.2 Claude Code Conventions in 2026 (Research)

Per [Claude Code Cheat Sheet 2026](https://www.claudedirectory.org/blog/claude-code-cheat-sheet), the [Slash Commands reference](https://learn-prompting.fr/blog/claude-code-slash-commands-reference), and [Toolradar's skill roundup](https://toolradar.com/blog/best-claude-code-skills-2026), the current best-practice shape of a Claude-Code-friendly repo:

- **`CLAUDE.md` at repo root** — read by Claude at the start of every session. Should be **short** (a 30-line CLAUDE.md beats a 300-line one). Contains: project overview, key commands, important files, conventions.
- **`.claude/skills/<name>/SKILL.md`** — the modern, recommended format for project-specific workflows. Skills can be invoked as slash commands AND autonomously by Claude when context matches. The older `.claude/commands/` format still works but skills are preferred.
- **Commit the `.claude/` directory** — share the team's lexicon across contractors and future-you.

Essential commands per the [Cheat Sheet](https://blakecrosley.com/guides/claude-code-cheatsheet):

- `/init` — initialize a CLAUDE.md from scanning the repo
- `/review` — code-review the working changes
- `/compact` — compress context when the conversation gets long
- `/cost` — check token usage
- `/help` — list available commands

### 5.3 Step-by-Step Bootstrap

Here is the recommended sequence to start the Story-Tail Adventures codebase with Claude Code. Each step is a single conversation with Claude or a short series of them.

#### Step 1 — Create the monorepo and scaffolding

Set up the monorepo with the four sub-projects per Data Model §21.1. The recommended top-level tooling is Turborepo or Nx (either works; Turborepo has a slightly simpler learning curve). Use `npm` workspaces for the JavaScript/TypeScript side and the Compose Multiplatform Wizard for the mobile side.

```
storytail/
├── mobile/                    # Gradle + KMP — Android + iOS only
│   ├── shared/
│   ├── androidApp/
│   └── iosApp/
├── web/                       # Next.js + React + TypeScript
├── supabase/                  # Database migrations + Edge Functions
│   ├── migrations/
│   └── functions/
├── contracts/                 # OpenAPI + generated TS + generated Kotlin
└── package.json               # Workspace root (Turborepo)
```

> **Amended 2026-11-06.** The target tree is now `mobile/`, `web/` (a Go module: pages and the
> API), `supabase/` (migrations, tests, config; no `functions/`) and `contracts/`. During the
> move the Go module is built in `web/` beside the Next.js `web/` (`docs/GO-MIGRATION.md`).

#### Step 2 — Drop in the design system

For the mobile app, copy the four Kotlin files from `Web Rewrite/design/compose-theme/` into `mobile/shared/src/commonMain/kotlin/com/storytail/ui/theme/`:

- `StoryTailColors.kt`
- `StoryTailTypography.kt`
- `StoryTailShape.kt`
- `StoryTailTheme.kt`

Add Poppins, Caveat, and JetBrains Mono to `mobile/shared/src/commonMain/composeResources/font/`. Update `StoryTailTypography.kt` to point `PoppinsFamily`, `CaveatFamily`, `MonoFamily` at the bundled resources.

For the web app, copy the three CSS files from `Web Rewrite/design/source-prototype/styles/` into `web/styles/` and import `tokens.css` from the Next.js root layout. The CSS variables become available to every component. Style with MUI v9 on top: the theme in `web/lib/mui/theme.ts` reads the same values from `web/lib/mui/tokens.ts`, and the CSS variables stay for the few plain-CSS rules that must work before hydration. For type-safe access, also import the parallel `design-tokens.ts` file (described in Section 6 of the Design System spec).

#### Step 3 — Create CLAUDE.md

In the repo root, create a short CLAUDE.md. Example:

```markdown
# Story-Tail Adventures — Web & Mobile CRM Rewrite

A custom CRM replacing Travefy for Story-Tail Adventures (hosted by Inteletravel).
This is a Kotlin Multiplatform mobile app with a Go web app and API.

## Authoritative project documents
- BRD: `docs/BRD.md`
- Screen Inventory: `docs/Screen-Inventory.md`
- Data Model: `docs/Data-Model.md`
- Design System: `docs/Design-System.md`
- Tech Recommendations: `docs/Tech-Recommendations.md`

Read these before answering anything substantive about features, screens,
entities, or the design system.

## Stack
- KMP shared module (Kotlin) — mobile only: domain types, validation, API clients
- Compose Multiplatform — Android + iOS UI
- Go (one service on Render): web pages as server-rendered HTML, and the API mobile calls
- Supabase: Postgres + Auth + Storage + pg_cron + migrations
- No payment SDK and no card data anywhere (clients pay suppliers through pay links)

## Key conventions
- All money is stored as `bigint` cents with explicit `char(3)` currency code (`int64` in Go).
- Every UUID is v7 (time-ordered).
- Every mutating API handler writes an AuditEvent via the shared audit helper.
- Mobile and the API share the contract via OpenAPI + codegen; do not hand-write the contract twice.

## Common commands
- Run web and API: `cd web && go run ./cmd/server`
- Test web and API: `cd web && go test -race ./...`
- Run Android: open `mobile/` in Android Studio, Run
- Run iOS: open `mobile/iosApp/iosApp.xcodeproj` in Xcode, Run
- Build mobile shared: `cd mobile && ./gradlew :shared:build`
- Reset the local DB: `supabase db reset`
- Generate API types from OpenAPI: `npm run generate -w contracts`

## What NOT to do
- Don't add cardholder data fields to the data model.
- Don't introduce SDKs that haven't passed a security review.
- Don't refactor screen-level structure that deviates from the Design System
  without first checking the Screen Inventory's Pattern Mapping.
```

Better: run `/init` in Claude Code first, let it scan the repo, then edit its output down to something tight like the above.

> **Amended 2026-10-16.** The Stripe lines in this example are out of date: there is no Stripe
> and no PAN reveal. The repo's real `CLAUDE.md` carries the current rules.

#### Step 4 — Set up project Skills

Create skills in `.claude/skills/`:

- **`new-screen/SKILL.md`** — "Implement a screen from the Screen Inventory. Args: screen ID (e.g., `2.2.3 Trip Detail`). Reads the inventory, the matching prototype JSX in `docs/design/source-prototype/screens/`, and builds the Compose (or React) implementation following the design tokens."
- **`new-entity/SKILL.md`** — "Add an entity from the Data Model. Generates the Flyway migration, the Exposed DSL table, the Kotlin data class in the shared module, and the Ktor route stubs."
- **`audit-pci/SKILL.md`** — "Check whether a code change touches PCI scope. Greps for card-data adjacent code, checks logging configs for PAN-scrubbing, verifies no Stripe `PaymentMethod` IDs are returned in API responses to client roles." (Amended 2026-10-16: with no Stripe, the useful checks are that no code accepts, stores, logs or displays a card number, and that pay-link writes are `https://` only, advisor-only and audited.)
- **`run-vulnerability-scan/SKILL.md`** — "Trigger a quarterly ASV scan and capture the report."

Commit `.claude/` to source control.

#### Step 5 — Build the database first

Have Claude generate the initial Supabase migrations from the Data Model. The Data Model already has Postgres DDL inline; Claude can transcribe it directly into `supabase/migrations/<timestamp>_initial.sql`. Apply with `supabase db push` against a local Supabase project (started via `supabase start`). Verify the schema in the Supabase Studio UI.

#### Step 6 — Build one Phase 1 screen end-to-end

Don't try to build all 168 screens in parallel. Pick one MVP-critical screen — **2.1.1 Login** is a good choice because it touches auth, the design system, and both mobile + web — and build it end-to-end:

1. Compose Multiplatform login screen (`mobile/shared/.../ui/auth/LoginScreen.kt`)
2. Next.js login page (`web/app/login/page.tsx`)
3. Both clients call Supabase Auth directly via the official SDKs (no Edge Function needed for login itself — Supabase Auth provides REST/SDK endpoints)
4. Once logged in, both clients hold a Supabase JWT and use it to call Edge Functions for sensitive operations

This proves the architecture works before broadening. From there, you can parallelize: one feature area per developer / per week.

#### Step 7 — Establish the verification loop

Set up Claude Code to use **plan mode** for non-trivial work and **sub-agents** for verification:

- Plan mode (Shift+Tab to toggle) — Claude proposes a plan before editing files. Use it for any change touching multiple files.
- Code review sub-agent — after Claude finishes a feature, dispatch a code-reviewer sub-agent to check the diff. Anthropic ships one in Claude Code by default.
- PCI-audit Skill — run before each release.

#### Step 8 — CI + deploy from day one

Don't wait until Phase 1 is done to set up CI. Add a GitHub Actions workflow that, on every PR:

- Runs `npm test` for the web and contracts packages
- Runs `cd mobile && ./gradlew check` for mobile
- Verifies Edge Functions compile via `supabase functions verify`
- Verifies migrations apply cleanly via `supabase db push --dry-run`

On merges to `production` (the release branch — there is no `main`), ownership is split in
two, so that no Supabase credential ever has to enter GitHub:

- **Supabase's GitHub integration** applies new migrations and deploys the Edge Functions
  declared in `config.toml`, server-side over its own OAuth connection. Nothing in
  `.github/workflows/` runs `supabase db push` or `functions deploy`.
- **`.github/workflows/deploy.yml`** deploys the web app to Render through Render's API (not
  Render's own branch watching, which `render.yaml` disables with `autoDeploy: false` so that
  CI gates every deploy), then cuts a GitHub Release naming the migrations that shipped
  alongside it. It deploys by `commitId`, so production runs the exact commit CI tested rather
  than the branch tip. It gates on CI via
  `workflow_run`, so a red build cannot deploy on the automatic path. A manual
  `workflow_dispatch` bypasses that gate by design — the escape hatch for a red job in a stack
  the frontend does not touch — and compensates by refusing any ref but `production`.
- Mobile artifacts (AAB for Android, IPA for iOS) build for staging via Fastlane or EAS

Because the two halves run on separate machines with separate logs, the GitHub Release is the
only record of what shipped together. Note the consequence of the split: `config.toml`'s auth
settings configure the *local* stack only, so the hosted project's auth config is set in the
dashboard and `.github/scripts/check_auth_config.py` does not cover it.

### 5.4 Working Style with Claude Code

A few patterns that tend to compound nicely:

- **Use `@-mentions` for file references.** Don't paste files into the chat — `@docs/BRD.md` is cleaner, gets tokenized better by Claude, and shows up in the audit log.
- **Keep CLAUDE.md short.** Add things, but prune them too. If a section hasn't been useful in three weeks, delete it.
- **Use Skills for repeated workflows.** The first time you write "implement screen X", you might prompt manually. After the second or third time, codify it as a Skill.
- **Use sub-agents for verification.** Don't have the same Claude that wrote the code also review it. Spawn a separate code-reviewer sub-agent with no prior context.
- **Don't trust the build script — run the tests.** Claude will tell you "I built and tested this" — always verify by running the actual commands. Trust but verify.
- **Commit `.claude/`.** Your skills are project artifacts. Treat them like code.

---

## 6. Recommended Stack — One-Page Summary

| Layer | Choice | Why |
|---|---|---|
| Mobile UI (Android + iOS) | Compose Multiplatform | Stable, shares code via KMP module |
| Web UI | Go, server-rendered HTML (htmlx, read-only) (since 2026-11-06; Next.js until each screen moves) | Crawlable pages, small memory, few moving parts; see `docs/GO-MIGRATION.md` |
| KMP shared module | Mobile only (Android + iOS) | Domain types, validation, API clients for mobile |
| Backend / server-side logic | The same Go service (since 2026-11-06; Edge Functions until each is ported) | Travel APIs, audit, email, push, cron targets; one codebase with the pages |
| Database | Supabase Postgres | Matches Data Model, SOC 2 + HIPAA |
| Auth | Supabase Auth | Replaces Auth0/Clerk recommendation |
| File storage | Supabase Storage | Same platform |
| Real-time | Supabase Realtime | Postgres logical replication → WebSocket |
| Payments / card vault | ~~Stripe Elements + Stripe Mobile SDKs~~ None (since 2026-10-16) | Clients pay suppliers through pay links; no cardholder data, out of PCI scope |
| Web hosting | Render (Starter) | Vercel blocked the account 2026-10-26 under its fair use guidelines, which limit Hobby to non-commercial use; see `docs/RENDER-MIGRATION.md` |
| Backend hosting | Render, the same service as the web app | Still one host; no separate backend tier |
| Email | Postmark or Resend | Transactional only |
| Observability | Sentry | Free tier covers MVP |
| ASV scans | ~~Trustwave / SecurityMetrics / Qualys~~ Not needed (since 2026-10-16) | Was a quarterly PCI requirement; no card data now |
| API contract | OpenAPI spec + generated TS types + generated Kotlin types | One source of truth across mobile + web + backend |
| Build tool | Turborepo or Nx monorepo · Gradle (mobile) · npm workspaces (web/contracts) · Supabase CLI · Go toolchain (`web/`, since 2026-11-06) | Standard for each toolchain |
| CI/CD | GitHub Actions | Standard, free for small repos |
| Workflow | Claude Code with `CLAUDE.md` + Skills | Documented in Section 5 |

Estimated **MVP run-rate cost**: $50–$250/month across all services at launch volume — the Supabase free tier plus one Render Starter instance cover early traffic. Render is $7/month for the instance and meters bandwidth separately (5 GB/month included on a Hobby workspace, then $0.15/GB), so Cloudflare's free tier in front is doing real work on the bill as well as on bot traffic.

---

## 7. Open Questions

A few decisions still need confirmation with stakeholders before final commit.

**Supabase Auth — MFA validation.** Resolved. TOTP through Supabase Auth carries the agent's required-MFA flow, and agent MFA is enforced on the server as of 2026-10-16, not only nudged by the web proxy:

- **Edge Functions.** `requireAgentId` (`supabase/functions/_shared/agent.ts`) refuses any agent session whose JWT is not `aal2`, with a 403 whose body says to finish signing in with the authenticator code. Every agent route calls it, so one check covers them all. §3.9's `account-admin` keeps its own stricter `requireRecentMfa` step-up on top.
- **Database reads.** `public.current_agent_id()` returns NULL unless `auth.jwt() ->> 'aal'` is `aal2`. Every `agent_*` read accessor resolves the caller through it, so an `aal1` agent reads empty results rather than their book. Fail closed.
- **Web.** `web/lib/supabase/middleware.ts` sends an agent with no verified factor to `/mfa/setup` and an `aal1` agent with one to `/login/mfa` before any `(agent)` page renders.
- **Mobile.** The session gate in `App.kt` does the same: no factor goes to the MFA setup screen, `aal1` to the challenge, before `AgentRoute` loads.

Clients are unaffected; MFA stays optional for them. Before a release that carries this, every agent account in that environment must have a verified TOTP factor, or the advisor will be routed to setup on next sign-in.

**Edge Functions execution limits.** Supabase Edge Functions have a 150-second execution limit on the free tier (2× that on Pro). Verify that the longest-running Edge Function (likely Inteletravel CSV import for large statements, or a Stripe Vault and Forward call with a slow supplier endpoint, which no longer applies since 2026-10-16) fits comfortably within that budget. If not, the workaround is to break the work into smaller Edge Functions or use a queue pattern with Supabase Realtime triggers.

**App address.** The Render-assigned URL, decided 2026-10-27: `https://storytail-web.onrender.com`, from the service name in `render.yaml` (`SITE_ORIGIN` in `.github/workflows/deploy.yml`). Render appends a suffix if that name is taken globally, so confirm it against the service's own address the first time; a mismatch fails the deploy before it ships. Whatever it names is crawlable (`web/app/seo.ts` serves `allow: "/"`), and `web/content/public/proof.ts` still reports unverified claims, placeholder prices and unlicensed photos, so the brand domain `adventures.story-tail.com` waits for the content registry to be clean. Moving there later costs a rebuild, because `NEXT_PUBLIC_SITE_URL` is inlined at build time, not a migration. There is no separate app subdomain.

**Apple Developer + Google Play accounts.** Required to publish the mobile apps. Apple Developer Program is $99/year; Google Play is a one-time $25. Register these as soon as the build starts so app review timing doesn't gate launch.

**Stripe account setup.** *(Closed 2026-10-16: no Stripe account is needed. Stripe has left the stack.)* A Stripe business account in Story-Tail Adventures' name is required. Stripe will request business documentation. Note: even though Story-Tail is not the merchant of record on client purchases, you'll still want a Stripe account for tokenization and for any future planning-fee or B2B billing (the latter is currently prohibited by Inteletravel policy per BRD 10.5).

**Inteletravel API discovery.** The BRD's open question on whether Inteletravel offers any API access remains open. Worth checking with Inteletravel directly before Phase 2 commission reconciliation work begins.

**Supplier payment-method survey.** *(Closed 2026-10-16: moot. The app holds no cards, so api vs portal no longer picks a flow. Each payment milestone carries a pay link instead.)* Before Phase 1 ends, classify the top 10–20 suppliers Story-Tail books most by `payment_method_kind` (api vs portal — see Data Model §8.1). The ratio determines whether Stripe-only remains viable through Phase 2 or whether Spreedly should be added earlier. Start with the most-booked suppliers: Sandals (portal), Royal Caribbean (portal), Norwegian (portal), Carnival (portal), Inteletravel cruise tools (portal), Expedia (API). If the supplier mix is overwhelmingly portal-only — as is expected for Caribbean/all-inclusive specialists — the eventual Spreedly migration becomes a stronger case.


---

## 8. Sources

### KMP / Compose Multiplatform for Web

- [Get started with Kotlin/Wasm and Compose Multiplatform — JetBrains](https://kotlinlang.org/docs/wasm-get-started.html)
- [Present and Future of Kotlin for Web — JetBrains Blog](https://blog.jetbrains.com/kotlin/2025/05/present-and-future-kotlin-for-web/)
- [Compose Multiplatform for Web — JetBrains landing page](https://lp.jetbrains.com/cmp-for-web/)
- [Is Kotlin Multiplatform production ready in 2026? — kmpship.app](https://www.kmpship.app/blog/is-kotlin-multiplatform-production-ready-2026)
- [Kotlin/Wasm overview — Kotlin Documentation](https://kotlinlang.org/docs/wasm-overview.html)

### Supabase vs Firebase

- [Supabase vs Firebase: 8 Tests, 1 Winner [2026] — Tech Insider](https://tech-insider.org/supabase-vs-firebase-2026/)
- [Supabase vs. Firebase: a Complete Comparison in 2026 — Bytebase](https://www.bytebase.com/blog/supabase-vs-firebase/)
- [Supabase vs Firebase Database 2026: Complete Comparison — Structa](https://trystructa.com/blog/supabase-vs-firebase-database)
- [Supabase Review 2026 — Hackceleration](https://hackceleration.com/supabase-review/)

### PCI Compliance

- [What is PCI DSS compliance? — Stripe](https://stripe.com/guides/pci-compliance)
- [Can you use Stripe for PCI DSS? — cside Blog](https://cside.com/blog/can-you-use-stripe-for-pci-dss)
- [Do I Need PCI Compliance with Stripe? — PCI Policy Portal](https://pcipolicyportal.com/white-papers/need-pci-compliance-stripe-question-answer/)
- [PCI Compliance Checklist 2026: The Merchant's Guide to DSS 4.0.1 — Strictly Zero](https://strictlyzero.com/announcements/payments-announcements/pci-compliance-checklist-2026-the-merchants-guide-to-dss-4-0-1/)
- [PCI DSS Tokenization Guidelines — PCI Security Standards Council](https://www.pcisecuritystandards.org/documents/Tokenization_Guidelines_Info_Supplement.pdf)
- [PCI Security Standards Council Document Library](https://www.pcisecuritystandards.org/document_library/)
- [PCI DSS Compliance for SaaS (2026 Guide) — xflowpay](https://www.xflowpay.com/blog/pci-dss-compliance-for-saas)

### Card vaults and reveal (checked 2026-10-16)

- [Stripe Vault and Forward: forward card details to third-party API endpoints](https://docs.stripe.com/payments/vault-and-forward)
- [Evervault pricing](https://evervault.com/pricing)
- [PCI Vault](https://pcivault.io/)
- [VGS Platform on Capterra (pricing)](https://www.capterra.com/p/195135/VGS-Platform/)
- [Travefy help: viewing credit card information](https://intercom.help/travefy/en/articles/6741876-viewing-credit-card-information)

### Claude Code

- [Claude Code Cheat Sheet: Every Command, Shortcut, and Slash Command (2026) — Claude Directory](https://www.claudedirectory.org/blog/claude-code-cheat-sheet)
- [Claude Code Slash Commands: Complete Reference Guide 2026 — Learnia](https://learn-prompting.fr/blog/claude-code-slash-commands-reference)
- [Best Claude Code Skills in 2026: 20 Slash Commands to Install — Toolradar](https://toolradar.com/blog/best-claude-code-skills-2026)
- [How I use Claude Code (+ my best tips) — Builder.io](https://www.builder.io/blog/claude-code)
- [How to Use Claude Code: A Guide to Slash Commands, Agents, Skills, and Plug-ins — Product Talk](https://www.producttalk.org/how-to-use-claude-code-features/)
- [Slash Commands in the SDK — Claude Code Docs](https://code.claude.com/docs/en/agent-sdk/slash-commands)

---

*Story-Tail Adventures — Making Travel an Adventure*
