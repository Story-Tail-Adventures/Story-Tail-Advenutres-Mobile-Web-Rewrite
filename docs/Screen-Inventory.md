# Screen Inventory
## Story-Tail Adventures — Web & Mobile CRM Platform

**Document Owner:** Gyasi Story
**Audience:** Internal (Story-Tail Adventures team, design, engineering)
**Version:** 1.0 — Draft
**Date:** May 14, 2026
**Companion Document:** BRD.md

---

## How To Read This Document

This is a screen-level inventory of the Story-Tail Adventures platform. Every screen the client or agent encounters is described here, organized first by role (Client, Agent) and then by functional area. Each screen entry follows the same shape:

- **Purpose** — what the screen exists to do
- **Primary elements** — the major UI components on the screen
- **Key actions** — what the user can do here
- **Entry points** — how a user arrives at this screen
- **Related screens** — where the user typically goes next

This document is not a wireframe or visual design. It is a checklist for designers, engineers, and product reviewers to make sure no surface is forgotten. Where a screen is logically the same across web and mobile, it is described once and any platform-specific behavior is noted inline. Mobile-only or web-only screens are flagged explicitly.

Responsive design (mobile, tablet, web variants) is covered in Section 4. Cross-cutting concerns — error states, empty states, loading states — appear in Section 5 and apply to every screen in the inventory.

Administrator-role screens are out of scope for this document and will be inventoried in a separate companion document.

---

## 1. Screen Count Summary

| Area | Screens |
|---|---|
| Client — Public / Pre-Auth Surface | 12 (was 11) |
| Client — Authentication & Onboarding | 14 |
| Client — Dashboard & Trip Experience | 11 |
| Client — Self-Guided Search | 10 |
| Client — Payment & Card Authorization (retired 2026-10-16) | 0 (was 7) |
| Client — Account & Profile | 11 |
| Client — Messaging | 3 |
| Client — Mobile-Specific | 8 |
| Client — Group Trip Coordination (Future-Ready) | 4 |
| **Client total** | **73** (was 72) |
| Agent — Authentication & Activation | 10 |
| Agent — Dashboard & Pipeline | 3 |
| Agent — Client Management (CRM) | 12 |
| Agent — Trip Builder & Management | 16 |
| Agent — Proposal & Itinerary | 7 |
| Agent — Supplier Payments (was Payment & Card Management) | 4 (was 7) |
| Agent — Commission Tracking | 7 |
| Agent — Leads | 5 |
| Agent — Login Support / Account Admin | 7 |
| Agent — Messaging & Templates | 6 |
| Agent — Reporting | 9 (was 8) |
| Agent — Agent Profile & Settings | 5 |
| **Agent total** | **91** (was 90) |
| **Platform total** | **~164 screens** (was ~162) |

These counts include states, modals, and confirmation screens that meaningfully change what the user sees. They do not count every individual tab within a single screen.

> **Amended 2026-10-16 — ten screens fewer.** §2.4's seven client card screens are retired,
> and §3.6 drops three of its seven (3.6.3, 3.6.4, 3.6.7), so the platform is about 162
> screens, not 172. The client's pay button and "I've paid" are parts of 2.2.3, not new
> screens. Retired and removed screens keep their numbers and headings below as a record.
> Other docs and CLAUDE.md that say "172 screens" are now out of date by ten.
>
> **Amended 2026-10-21: two screens more.** 2.0.12 Message Gyasi (the public form that makes a
> lead) and 3.11.9 Lead Sources (3.8.5 moved into Reports). §3.8 keeps five: 3.8.5 becomes Add
> Lead. See BRD §6.5 (2026-10-21).

---

## 2. Client Screens

### 2.0 Public / Pre-Auth Surface

**Phase:** Most of this section is **Phase 2** per BRD Section 13.2 (self-guided search and lead generation). The two MVP-bound screens are 2.0.1 (App Subdomain Public Landing) and 2.0.7 (Footer Pages) — those exist from MVP because the app subdomain needs *some* unauthenticated front door and legal pages. Screens 2.0.2 through 2.0.6 (About / How It Works, Public Search Landing, Public Search Results, Public Property/Cruise/Tour Detail, Sign-up Gate) ship with the Phase 2 self-guided search release.

The screens an unauthenticated visitor encounters before signing in or creating an account. These live in the app (at its own address, such as https://app.example.com) and complement — but do not replace — the marketing site at adventures.story-tail.com.

**Note on scope:** The BRD explicitly puts replacing the marketing site at adventures.story-tail.com *out* of Phase 1. The public screens described here are the pre-auth entry surface for the app subdomain only. They should drive registration or visit-back to the marketing site, not duplicate it.

**September 2026 design iteration.** The Claude Design project reorganised this section as "Public landing pages" and added four topic/advisor pages — 2.0.8 Caribbean, 2.0.9 Cruises, 2.0.10 Honeymoons, 2.0.11 About Gyasi. They are curated editorial pages (no travel-API dependency) that complement, not replace, adventures.story-tail.com, and carry the **P2** marker like the rest of the lead-generation surface. All eleven were built ahead of phase in September 2026 (user decision); the public search/results/detail pages run on Gyasi's curated catalog until the Phase 2 API search replaces the data source.

**Public top bar navigation** (all 2.0.x screens): Explore (2.0.3) · Caribbean (2.0.8) · Cruises (2.0.9) · Honeymoons (2.0.10) · About Gyasi (2.0.11), plus "Sign in" and "Create account", and a light/dark toggle after them. The footer on every public screen links the 2.0.7 legal pages, How it works (2.0.2) and the marketing site.

> **Amended September 2026, built as amended — the toggle.** It sits last in the bar, after the auth cluster, and that position is forced rather than chosen: exactly one `margin-left: auto` is ever active in this header (the hamburger carries one below `lg`, the auth cluster carries one from `lg`), and flexbox splits free space equally among multiple auto margins — so a toggle with its own would land in the middle of the bar. Below `md` the bar floats transparent over the hero photo on five routes, so the toggle takes a glass chip there and drops it when the bar goes solid at 768px. See Design-System §10.1 for why the control is here and not on a settings screen.

#### 2.0.1 App Subdomain Public Landing
**Purpose:** Greet anonymous visitors at the app's address (such as https://app.example.com) and direct them into the right next action.
**Primary elements:** Brand hero (rotating destination imagery); single-sentence value prop ("Your Story-Tail Adventures portal — view trips, authorize payments, and explore your next adventure"; *amended 2026-10-16: "authorize payments" goes with §2.4, for example "view trips, stay close to your advisor, and explore your next adventure"*); "Sign in" CTA; "Create an account" CTA; "Take a quick tour" link; "Browse trip ideas" link (to Public Search Landing); footer with link to the marketing site and legal pages.
**Key actions:** Sign in; register; browse anonymously; navigate to marketing site; tour.
**Entry points:** Direct URL; marketing-site CTAs; email-footer links from Gyasi's outbound emails.
**Related screens:** Login, Registration, Public Search Landing, About / How It Works.

#### 2.0.2 About / How It Works
**Purpose:** Explain what the portal does and how working with Gyasi works — short enough to read in under 90 seconds.
**Primary elements:** Three-step explainer (Ask → Plan Together → Travel); short Gyasi bio with photo; testimonial carousel; FAQ section (Do I pay a planning fee? — answered no; What does Inteletravel mean? — short answer; etc.); "Create an account" CTA at the bottom.
**Key actions:** Read; tap FAQ; register; contact agent.
**Entry points:** App Subdomain Public Landing "Take a tour"; nav footer.
**Related screens:** Registration, Public Search Landing.

#### 2.0.3 Public Search Landing (No Account)
**Purpose:** Let prospective clients browse trip inspiration without creating an account, then nudge them toward registering when they're ready to take an action.
**Primary elements:** Same Inspiration Hub layout as 2.4.1 but with a persistent "Sign in or create an account to save searches" banner; primary search bar; curated inspiration tiles; featured destinations; trust badges (Inteletravel hosted, certified destinations); no "saved searches" or "favorites" sections (those require account).
**Key actions:** Run a search anonymously; tap an inspiration tile; sign in or register at any time.
**Entry points:** App Subdomain Public Landing "Browse trip ideas"; marketing-site search CTA; direct deep link.
**Related screens:** Public Search Results, Registration, Login.

#### 2.0.4 Public Search Results (Browse Anonymously)
**Purpose:** Display search results to anonymous visitors with the same content as the authenticated experience but with action-gated CTAs.
**Primary elements:** Filter rail; result cards (property/cruise/tour); price; "Save for later" buttons that prompt registration; "Request a quote" buttons that prompt registration; soft persistent banner.
**Key actions:** Browse; filter; sort; attempt to save or request quote (triggers Sign-up Gate).
**Entry points:** Public Search Landing.
**Related screens:** Public Property/Cruise/Tour Detail, Sign-up Gate, Property/Cruise/Tour Detail (authenticated).

**Hotels mode, added 2026-09-09 (P2).** 2.0.4 now renders two catalogs behind a mode switch:
**Gyasi's picks**, the curated catalog described above and still the default, and **Hotels**,
a live SerpApi Google Hotels search for the dates on the search bar. A search carrying dates
lands on Hotels; the mode is otherwise derived, so it stays out of the URL until it is chosen
explicitly. The Hotels rail borrows §2.3.3's vocabulary — **price, star rating, amenities** —
rather than the curated rail's trip type / vibe / budget, because those are catalog concepts
with no provider equivalent; each mode echoes the other's filters as hidden inputs so
switching is lossless. Sort drops "price high to low" in Hotels mode, which the provider
cannot do. Hotel cards carry an indicative nightly rate and **never** a booking site's name,
logo or link (Free-Travel-APIs §1.3.5), and the name is not a link because there is no public
hotel detail page — the terminal action is a quote request. Five empty states, including
§5's stale-data affordance when the response is served from cache and a budget-exhausted
state that falls back to the curated catalog rather than erroring.

**Search caps, ruled 2026-12-22.** Hotels mode runs at most 10 paid searches an hour for one
visitor and 30 a day for the whole site, counting only searches the provider answered, and
sends at most three times that many requests. Over the day's cap the page shows the
budget-exhausted state, whose words fit a spent day and a spent month alike. Over the hour's cap it shows a sixth state, which says search will be
ready again within the hour. Both keep Gyasi's picks and the way to message him. There is no
cache, so the stale-data affordance above does not appear on the web.

#### 2.0.5 Public Property / Cruise / Tour Detail
**Purpose:** Full detail page for a search result, anonymously viewable.
**Primary elements:** Same content as authenticated Detail screen (gallery, description, amenities, itinerary); "Favorite" and "Request a Quote" CTAs that prompt registration; "Message Gyasi without an account" link (opens a prefilled email — see the phase note).
**Key actions:** View; attempt to favorite/quote (gate); message agent via low-friction lead form.
**Entry points:** Public Search Results.
**Related screens:** Sign-up Gate, Quote Request Form (post-auth).
**Phase note (amended 2026-09-09):** "Message Gyasi without an account" is a prefilled email
link, and now stays one. It previously read "Phase 2 replaces the link target with lead
capture" — but per BRD §6.5 a quote request creates a Trip, which requires an account, so
there is no lead to capture. The email is the whole of the no-account path: it is the only
thing on this screen a visitor can do without signing up, which makes it load-bearing rather
than a placeholder.

**Superseded 2026-10-21 (BRD §6.5).** The email link is replaced by the 2.0.12 form, which makes
a lead in the platform, carries what the visitor was viewing, and is counted. "Message Gyasi
without an account" now opens `/message` with the trip attached.

#### 2.0.6 Sign-up Gate / Quote Request Prompt
**Purpose:** Convert browsing into account creation at the moment of high intent.
**Primary elements:** Contextual headline ("Almost there — create an account to send Gyasi your trip details"); short value prop (3 bullets); inline registration form (name, email, password) with social-login options; "Already have an account? Sign in" link; "Continue as guest with just email" fallback (opens a prefilled email to Gyasi — see the implementation note).
**Key actions:** Register; sign in; submit as guest.
**Entry points:** Public Search Results CTAs; Public Property/Cruise/Tour Detail CTAs.
**Related screens:** Registration, Login, Welcome / First Login, Quote Request Confirmation.
**Implementation note (web):** ships as its own route (`/join?intent=…&trip=…`) with the Pattern J centered-card look, so it deep-links and works without JavaScript; the inline form carries first name, last name, email, password and the terms checkbox required by 2.1.2. "Continue as guest" follows the 2.0.5 phase note (email link).

**This screen is now a gate, not a nudge (2026-09-09).** Its purpose line says "convert
browsing into account creation at the moment of high intent", and per BRD §6.5 that is now
literal: a quote request writes a Trip, `trip.client_id` and `client.first_name`/`last_name`
are all `NOT NULL`, so there is no way to record an intent without a registered person. The
guest fallback is an email to Gyasi and carries no search context with it. Worth measuring:
if a visible share of visitors take the email rather than the form, the Lead domain
(Data-Model §11) is the designed fix and is deferred rather than deleted.

**Amended 2026-10-21 (BRD §6.5).** "Continue as guest" now opens the 2.0.12 form instead of an
email, and its message becomes a lead. A quote still needs an account: the guest path is a
message to Gyasi, not a quote request, and its copy must not promise a quote.

#### 2.0.7 Footer Pages (Privacy, Terms, Cookies, Accessibility)
**Purpose:** Legal and compliance pages reachable from any public or authenticated screen.
**Primary elements:** Standard legal copy; last-updated date; printable view; back-to-portal link.
**Key actions:** Read; print.
**Entry points:** Footer of every screen; explicit consent flows.
**Related screens:** Any screen with the global footer.

#### 2.0.8 Caribbean Landing Page
**Phase:** P2 (built ahead of phase, September 2026).
**Purpose:** Topic landing page for the business's core region — a curated Caribbean front door that turns browsing into quote requests and account creation.
**Primary elements:** Full-bleed hero ("A region built for rest."); sticky inquire bar, an editable form (destination · when · travelers · vibe → "Request a quote"; it submits to `/quote`, which opens 2.3.8 through the sign-up gate with those values filled in and the vibe as the note's starting text). Its cells start empty with the prototype's values as hints, except When, which reads "Flexible dates" rather than "Flexible · 7 nights" because the dates cell is a button whose label reads as a range already picked. Every other "Request a quote" on 2.0.8–2.0.10 opens 2.3.8 for the topic directly, not the gate back to this page; three-point intro band (handled details, honest prices, rest you bring home); island tile strip (Turks & Caicos, Bahamas, St. Lucia, Jamaica, Aruba, BVI); hand-picked trip grid with $/$$/$$$ range chips, "Request quote" and save CTAs; "See all" link into Public Search Results; closing CTA band; footer.
**Key actions:** Request a quote (→ Sign-up Gate); save a trip (→ Sign-up Gate); open a trip's Public Detail; tap an island (→ Public Search Results); message Gyasi without an account.
**Entry points:** Public nav "Caribbean"; App Subdomain Public Landing; marketing-site links.
**Related screens:** Public Search Results, Public Property / Cruise / Tour Detail, Sign-up Gate.

#### 2.0.9 Cruises Landing Page
**Phase:** P2 (built ahead of phase, September 2026).
**Purpose:** Topic landing page for cruising — family, adults-only and group sailings, with the lines Gyasi books.
**Primary elements:** Full-bleed hero ("A floating Sabbath, every morning new."); sticky inquire bar, an editable form (destination · when · travelers → "See what's sailing", the live sailing search in Public Search Results' Cruises mode — no vibe cell, deliberately unlike the prototype, because live sailings cannot filter on it). Two hints differ from the prototype on purpose: Destination reads "Caribbean", not "Caribbean cruise", which the sailing search matches to nothing when typed back in, and When reads "Flexible dates" as on 2.0.8; "Who it's for" cards (family / adults-only / group); cruise-line chip row; hand-picked sailings grid; "See all" link; closing CTA band.
**Key actions:** Request a quote; save; open a sailing's Public Detail; message Gyasi.
**Entry points:** Public nav "Cruises"; inspiration tile "Family cruises".
**Related screens:** Public Search Results, Public Property / Cruise / Tour Detail, Sign-up Gate.

#### 2.0.10 Honeymoons Landing Page
**Phase:** P2 (built ahead of phase, September 2026).
**Purpose:** Topic landing page for honeymoons — the most personal trip Gyasi plans.
**Primary elements:** Tall full-bleed hero ("The first rest, after the I-do's."); sticky inquire bar, an editable form (destination · when · travelers · vibe → "Request a quote", handed to 2.3.8 as on 2.0.8); a note from Gyasi; "Three ways to honeymoon" cards (adults-only resorts / overwater bungalows / multi-stop); featured packages grid; an opt-in card for couples who want a faith-shaped rhythm to the week (voice: Design System §2.2, §2.5 — offered, never assumed); closing CTA band.
**Key actions:** Request a quote; save; open a Public Detail; see the curated list (→ Public Search Results filtered to honeymoons); message Gyasi.
**Entry points:** Public nav "Honeymoons"; inspiration tile "Honeymoons".
**Related screens:** Public Search Results, Public Property / Cruise / Tour Detail, Sign-up Gate.

#### 2.0.11 About Gyasi
**Phase:** P2 (built ahead of phase, September 2026).
**Purpose:** The advisor page — who Gyasi is, why Story-Tail exists, and the proof behind it. Complements 2.0.2 (how the portal works) rather than repeating it.
**Primary elements:** Gradient hero with portrait ("Hi, I'm Gyasi."), "Request a quote" and "Message me first" CTAs; stats strip (travelers served, rating, reply time, years); the story (bio paragraphs, signed in the script face); credentials list; testimonials; FAQ; closing CTA band. Every figure, credential, testimonial and biographical claim comes from the marketing-claims registry (`web/content/public/proof.ts`) and is flagged until verified; a strict production build refuses to ship unverified claims.
**Key actions:** Request a quote; message Gyasi; read; expand FAQ.
**Entry points:** Public nav "About Gyasi"; the Gyasi card on 2.0.2 and 2.0.5; footer.
**Related screens:** About / How It Works, Sign-up Gate.

#### 2.0.12 Message Gyasi (no account)
**Phase:** P2 (added 2026-10-21, BRD §6.5).
**Purpose:** Let a visitor who will not create an account send Gyasi a note, and make it a lead
the platform tracks (Data-Model §11), instead of an email that leaves the site.
**Primary elements:** Short intro in Gyasi's voice; "About: [trip or topic]" line when opened
from one; first name (required), last name, email (required), phone, message (required, up to
2,000 characters); a hidden field only bots fill; "Send to Gyasi" button; the line "Gyasi will
only use this to get back to you and see where people find us", linked to the Privacy page; no
consent checkbox. *(The ruled wording was "Gyasi will only use this to reply to you"; the
brand-voice review on 2026-10-21 widened it, because the page, the trip or topic and the
campaign tag are also kept for 3.11.9, and "only to reply" would be untrue.)* After sending,
an on-screen thank-you that uses the settled reply-time string ("Usually replies the same
day") and a gentle link back to browsing. **No email is sent to the visitor** (a form that
mails any typed address can be used to send mail to strangers).
**Key actions:** Send.
**Entry points:** Every "Message Gyasi" link on the public surface (landing, how it works, About
Gyasi, topic pages, results, detail) and 2.0.6's "Continue as guest". Web: `/message`, which
works without JavaScript like `/join`; Android: a public-flow screen.
**Related screens:** Sign-up Gate (the quote path, for comparison), 2.0.7 Privacy.
**Rules:** a send from an address already on a client record is still saved (linked, "Already a
client") and still alerts Gyasi; the visitor sees the same thank-you either way, so the form
never confirms whether an address belongs to a client. Spam answers (hidden field filled, sent
in under three seconds) look like success and save nothing; more than five sends in an hour
from one network address gets a calm "Please try again a little later".

---

### 2.1 Authentication & Onboarding

#### 2.1.1 Login Screen
**Purpose:** Authenticate a returning client.
**Wrong password:** one answer whether or not the account exists, saying a new password can be chosen, with a link to 2.1.4.
**Primary elements:** Story-Tail branded header; email field; password field; "Sign in" CTA; "Sign in with Google" button (no Apple button: ruled out 2026-12-23, BRD §6.1); "Forgot password?" link; "Create an account" link; legal footer.
**Key actions:** Sign in with credentials; sign in with social; navigate to registration or password reset.
**Entry points:** App launch; logged-out web visit; deep link to an authenticated screen.
**Related screens:** MFA Challenge, Dashboard, Forgot Password, Registration.

#### 2.1.2 Registration / Sign Up Screen
**Purpose:** Create a new client account.
**Primary elements:** Story-Tail branded header; first name; last name; email; password (with strength meter); password confirmation; checkbox for terms of service and privacy policy; "Create account" CTA; "Sign up with Google" (no Apple button: ruled out 2026-12-23, BRD §6.1); link to existing-account sign-in.
**Key actions:** Submit registration; sign up via social provider; review terms.
**The password typed here is not the one they keep:** *(2026-12-22)* it is cleared when the email is confirmed, and they choose their password then (2.1.5). The "check your email" panel says so.
**Entry points:** Login screen "Create an account" link; marketing site CTAs; referral links from agent.
**Related screens:** Email Verification, Welcome / First Login.

#### 2.1.3 Email Verification Screen
**Purpose:** Confirm the client owns the email address they registered with.
**Primary elements:** Confirmation message ("We sent a link to your email"); resend link CTA; help text; option to update email address.
**Key actions:** Resend verification email; update email; sign out.
**After the link:** *(2026-12-22)* on the web the link signs them in and leads straight to "Choose your password" (2.1.5). It has to be opened in the browser that signed up; in another one the email is confirmed but the visitor lands on sign-in, with a line pointing to "Forgot?". A phone sign-up's link always opens the website, never the app, so the phone screen explains the way through the website's "Forgot?".
**Entry points:** Post-registration; after an unverified user tries to access a sensitive feature.
**Related screens:** Login, Welcome.

#### 2.1.4 Forgot Password Screen
**Purpose:** Initiate password reset.
**Primary elements:** Email field; "Send reset link" CTA; helper text; link back to login.
**Key actions:** Request reset link.
**Entry points:** Login screen "Forgot password?" link.
**Related screens:** Login, Reset Password.

#### 2.1.5 Reset Password Screen
**Purpose:** Set a new password from a reset link.
**Primary elements:** New password field; confirm password; strength meter; "Update password" CTA. A "Current password" field comes first when the visitor did not arrive by a reset link (see below).
**Who may change it:** *(Ruled 2026-12-22.)* Setting a new password asks for the current password, unless the session came from a reset link. On the web the server decides that from the auth server's own record of how the session began, never from a cookie or the address bar. A reset link counts for ten minutes, for one change, and only in the session it opened; it still counts after the second factor. Any other signed-in session must type the current password, and nothing changes until it is right. After five wrong tries in fifteen minutes on one account, the form stops checking and points to the reset link.
**No password yet, or forgotten:** the same form has an "Email me a reset link instead" button. It mails the link to the account's own address and keeps the person signed in, which is the way through for somebody who joined with Google. No signed-in screen links here today.
**First password:** *(2026-12-22)* a login that signs in by email and has no password yet (Data-Model §5.1.1) sees "Choose your password" with no current password to give, and goes on to where they were headed once it is saved. Both places a link finishes, `/auth/confirm` and `/auth/callback`, send such a login here first. Whether it has a password is the database's answer about the caller's own login, never something in the form, the address or a cookie; with no answer, the form asks for the current one.
**Key actions:** Set new password.
**Entry points:** Tapping the reset link from email; any other emailed link, for a login with no password yet.
**Related screens:** Login.

#### 2.1.6 MFA Setup Screen
**Purpose:** Enable multi-factor authentication. MFA is optional for clients but strongly encouraged once they store a payment card; it is required for agents (see 3.1.6). *(Amended 2026-10-16: clients never store a card now (§2.4 retired), so MFA stays optional and encouraged, with no card trigger.)*
**Primary elements:** Explanation of MFA benefits; choice of MFA method (authenticator app, SMS, email); QR code or phone number entry; backup codes display; confirmation field.
**Key actions:** Choose method; verify enrollment; download backup codes.
**Entry points:** Security Settings (self-initiated); soft prompt after the client adds their first payment card *(retired 2026-10-16 with §2.4)*.
**Related screens:** Security Settings, MFA Challenge.

#### 2.1.7 MFA Challenge Screen
**Purpose:** Validate a second factor during login.
**Primary elements:** Method indicator; code entry field; "Verify" CTA; "Use a backup code" link; "Resend code" link.
**Key actions:** Enter verification code; switch methods; resend.
**Entry points:** Post-credential authentication for MFA-enabled accounts.
**Related screens:** Dashboard.

#### 2.1.8 Social Login / Account Linking Screen
**Purpose:** Handle the case where a social login email matches an existing email account, prompting the user to link.
**Primary elements:** Notice that an account already exists; option to sign into the existing account to link; option to use a different email.
**Key actions:** Sign into existing account; cancel link.
**Entry points:** OAuth callback when an email collision is detected.
**Related screens:** Login.

#### 2.1.9 Welcome / First Login Screen
**Purpose:** Greet the first-time client warmly and orient them.
**Primary elements:** Branded hero with a personal welcome from Gyasi; brief tour of key features (3–5 cards); "Get started" CTA; option to skip.
**Key actions:** Start onboarding; skip to dashboard.
**Entry points:** First successful login after registration.
**Related screens:** Profile Completion, Travel Preferences, Dashboard.

#### 2.1.10 Profile Completion Screen
**Purpose:** Capture core profile data needed for trip planning.
**Primary elements:** Phone number; mailing address; date of birth; emergency contact (name, phone, relationship); passport info (number, expiry, country of issue — optional but encouraged); "Save & continue" CTA; "Skip for now" link.

> Built September 2026, with two departures from the prototype worth recording.
>
> **The passport NUMBER is deferred; expiry and country of issue ship.** `travel_document.document_number_encrypted` is Sensitive PII that Data-Model §18.2 requires be encrypted under a backend-held DEK wrapped by a KMS key, with §18.3 auditing on every decryption. None of that is built — there is no crypto helper in `supabase/functions/_shared/` and no key management — and collecting a passport number in order to store it unprotected is worse than not collecting it. The expiry is what drives the renewal reminder, so it is the part travelers actually feel. The Edge Function refuses a `passport.number` key loudly rather than ignoring it. The field returns with the encryption pass.
>
> **The mailing address is six structured fields, not one line.** There is no free-text address column anywhere in the schema: `client.mailing_address_id` is a FK to `address`, whose `line1`, `city` and `country` are NOT NULL and whose country is `char(2)`. The prototype's single input would have to be parsed, and an address parser fails the first time somebody types an apartment number. Street, apt, city, region, postal code and country are collected and validated as a group — all three NOT NULL parts together, or none of them.
>
> **Today this screen is reachable only from the wizard.** The `(onboarding)` route group redirects anybody whose onboarding is finished to the dashboard, so the "account settings" entry point above belongs to **2.5.2 Personal Info Edit** — which is Pattern A where this is Pattern G, and is the right shape for editing. 2.5.2 should reuse `web/lib/validation/profile.ts` and the same Edge Function rather than growing a second set of rules.
>
> **Phone numbers are stored E.164** (Data-Model §6.1), normalised in both the form and the Edge Function. A number carrying a `+` is taken as given; a bare ten digits is assumed North American, and the field hint says so rather than assuming silently. A full libphonenumber dependency would need the third-party review CLAUDE.md requires.

**Key actions:** Save profile data; skip step.
**Entry points:** First-time onboarding; account settings.
**Related screens:** Travel Preferences, Dashboard, Personal Info Edit.

#### 2.1.11 Travel Preferences Capture Screen
**Purpose:** Learn how the client likes to travel so the agent can serve them better.
**Primary elements:** Preferred destinations (tag picker); travel styles (resort, cruise, adventure, romantic, family, group); dietary restrictions; accessibility needs; frequent flyer / loyalty program memberships; budget comfort range; favorite past trips (free text); "Save" CTA.

> Built September 2026. Four things the prototype could not express, all now in
> `docs/Data-Model.md` §6.2 and the migration `20260904124903_travel_preference_vocabulary`.
>
> **The budget slider is four bands.** The artboards show a dual-thumb range from $1k to
> $10k+; `travel_preference.budget_band` is one nullable `text` whose domain is
> {budget, mid, premium, luxury}. Two thumbs is two numbers, and storing them would mean
> three new columns (min cents, max cents, currency — CLAUDE.md rule 5) to capture a figure
> the client is guessing at. The four bands also match `lead.budget_band`, so a Phase 2 lead
> converts without translation. **The dollar figures behind the four labels are display copy,
> not data** — only the slug is stored, so they can be re-cut when Gyasi says where his trips
> actually sit. They were read off the prototype's demo slider and nobody has ratified them.
>
> **"Honeymoon" the label stores `romantic` the value.** Both this section and the Data
> Model name the value `romantic`; only the prototype says Honeymoon, and Honeymoon is the
> better label because it is what a person calls their trip. Flagged because the mapping is
> invisible in both artboards and a straight transcription produces a value nothing else in
> the system recognises — one the CHECK constraint now refuses outright.
>
> **The three slug arrays are closed and the free text has its own columns.** The prototype
> offers five diet chips and four accessibility chips, and neither set can say "severe tree
> nut allergy" or "CPAP, needs an outlet by the bed" — which are the sentences an advisor
> forwards to a resort. Rather than appending prose into arrays that agent-side filtering
> (§3.9.x) will group on, `dietary_notes` and `accessibility_notes` were added. `none` is
> stored explicitly and is mutually exclusive with a real answer: an empty array already
> means "never asked", and telling a kitchen "nothing to worry about" is a different fact.
>
> **The single loyalty text input is a two-column repeater.** The column holds
> `{program, number, tier}` objects; splitting `"Marriott Bonvoy 123"` on the last space
> credits somebody's miles to a program called Marriott.
>
> Two smaller notes. The chip groups **wrap rather than scroll** — §4.4 used to call them
> "scrollable chip groups" on mobile, and a horizontal scroller hides options on a screen
> whose instruction is "tag what's true"; that line is corrected. And every step now carries
> a **Back** affordance with completed rail steps as real links, which §4.3 requires of
> Pattern G and neither artboard drew.

**Key actions:** Tag preferences; save.
**Entry points:** Onboarding; account settings.
**Related screens:** Dashboard, Travel Preferences Edit.

#### 2.1.12 Travel Companions / Household Setup Screen
**Purpose:** Identify recurring travel companions so future trips can pre-populate travelers.
**Primary elements:** "Add traveler" form (name, relationship, date of birth, passport info if applicable); list of added companions; option to invite them to the platform (optional).

> Built September 2026, with the invite deferred and the passport number dropped.
>
> **"Invite them to the platform" cannot be honoured yet, and is deferred to P3.** Sending
> one needs four things the schema does not have or does not permit: an email address for
> the companion (`companion` has no email or phone column at all), a `client` row for them
> (`client_invite.client_id` is NOT NULL and FKs to `client`), an `agent_id` on that row
> (also NOT NULL — so a client-initiated invite would silently write a new record into an
> agent's book of business), and an issuing user (`client_invite.issued_by_user_id`, which
> is meant to be the agent). A traveler can legitimately supply none of them. Setting
> `is_invited_to_platform` without the workflow behind it only puts a lie in the database,
> so the control is not built; it returns with agent-side invite issuance.
>
> **No passport number, for two reasons rather than one.** The first is 2.1.10's: no column
> encryption yet. The second is specific to this screen and would survive the first being
> fixed — the onboarding migration re-granted `authenticated` every column of `companion`
> EXCEPT `passport_number_encrypted`, and Postgres checks column privilege on ANY reference,
> so the client surface cannot even ask whether a number is on file. A field that can be
> written and never read back, on a record kept for somebody else, is worse than no field.
> Expiry and issuing country are collected and are what drive the renewal warning.
>
> **The card subtitle shows an expiry, never a number.** The prototype prints
> "Passport B987654321 · 02/2031". Beyond the grant above, Data-Model §18.3 requires an
> `audit_event` for every decryption of that column — which makes rendering one per
> companion on every page load plainly wrong even once the crypto exists.
>
> **Editing a companion is a full replace, not a patch**, unlike 2.1.10's profile write: the
> form shows every field at once, so a field left empty means the traveler cleared it.

**Key actions:** Add companion; edit companion; remove companion.
**Entry points:** Onboarding (optional); account settings; trip creation flow.
**Related screens:** Dashboard, Personal Info Edit.

#### 2.1.13 Connect with Agent / Invite Code Screen
**Purpose:** Link the new account to trips the agent has already created in the system before the client registered. This is the bridge between "the agent set up a trip for me" and "I'm now in the portal".
**Primary elements:** Brief explanation ("If Gyasi has already started planning a trip for you, enter the code from your invitation email to link it to your account"); invite code input; "I don't have a code" link (skips to dashboard); auto-match notice if the platform detects existing records by email; option to message the agent for help.

> Built September 2026.
>
> **The screen reports the automatic match; it does not promise it.** The prototype's
> subtitle says "skip — we'll find them automatically by email", and by the time this
> screen renders that has already either happened or not: `handle_user_email_confirmed()`
> adopts a matching unclaimed client at email confirmation. This screen exists precisely for
> the cases where it could not — a different address, or two candidates and the trigger
> deliberately claiming neither. Telling somebody the automatic match is coming, on the
> screen that exists because it did not, is the one thing the copy must not do.
>
> **Redemption moves account ownership**, so it also moves everything the traveler entered
> on steps 2 through 4 — profile fields where the target has none, address, preferences,
> companions and travel documents — onto the target client, then disposes of the throwaway
> the sign-up created. Never overwriting what Gyasi already has: the agent has had the
> record for weeks and may know better than a sign-up form. The agent's spelling of the name
> wins, matching the precedent the confirmation trigger already sets.
>
> **Refusals are specific, and that is a considered departure from how sign-in behaves.**
> There, "no such account" and "wrong password" must be indistinguishable, because an email
> address is guessable from outside knowledge. A code is six characters of a 36-symbol
> alphabet and attempts are capped at ten per quarter-hour, so enumeration is not the live
> risk — a traveler whose invitation has sat in an inbox for five weeks is. They are told the
> code expired rather than left retyping it. Every attempt writes an `audit_event` carrying
> the outcome and never the code or its hash; refusals are recorded but do not feed the
> rate-limit counter, or each retry would extend its own lockout.
>
> **`trip` had row-level security enabled and no policy at all**, which for a client meant
> every SELECT returned zero rows — silently, because RLS filters rather than errors. The
> "trips already in your name" panel would have rendered empty for everybody. Fixed by
> `trip_self_select`, paired with a column grant that keeps `notes` (the agent's own) and
> `total_commission_cents` (not the client's number) out of reach. 2.2.1 and 2.2.2 needed the
> same policy.

**Key actions:** Enter code; skip; message agent.
**Entry points:** Post-registration onboarding; manual access from account settings.
**Related screens:** Onboarding Complete, Dashboard, Messages.

#### 2.1.14 Onboarding Complete / "You're All Set" Screen
**Purpose:** Confirm onboarding is done and celebrate the moment, with a clear next-action map.
**Primary elements:** Branded success illustration; checklist of what was set up (profile, preferences, companions, agent connection); recommended next actions ("View your upcoming trip", "Explore the search", "Message Gyasi").

> Deferred, September 2026: "option to fine-tune notification preferences before going to dashboard". `notification_preference` has RLS enabled with no policy, no row is created for a user by any path, and Screen 2.5.6 that would manage it is unbuilt — so the control had nowhere to link. It returns to this screen when 2.5.6 ships, which also needs to give the table a row-creation path (its `user_id` is the primary key, so a screen with no row has nothing to read).

> Built September 2026.
>
> **What the screen says is assembled from what is actually on file.** The prototype's
> subtitle is a fixed sentence — "Your profile, preferences, household, and existing trip
> with Sandals are all linked up" — which is true of the artboard and of nobody else. Every
> step of this wizard is skippable, so the traveler most likely to reach this screen having
> skipped things is exactly the one that sentence would mislead. The checklist names what
> was skipped rather than omitting it, in words and not only in an icon: a list showing only
> successes reads as a complete list, and somebody who skipped preferences would never learn
> the option is still open.
>
> **The third recommended action appears only when there is somewhere for it to go.** In-app
> messaging is Screen 2.6 and is unbuilt, so "Message Gyasi" is a mail client or it is
> absent — a card that looks like a way to reach him and is not one is worse than a row of
> two.

**Key actions:** Continue to dashboard; jump to a featured action.
**Entry points:** Completion of Connect with Agent (or skipping it).
**Related screens:** Dashboard, Notification Preferences, Search Landing, Trip Detail.

---

### 2.2 Dashboard & Trip Experience

> **All eleven screens built September 2026**, on web and on Android/iOS, against live Supabase data. This is the first section that reads real trip data, the first with an authenticated app shell, and the first where writes go through audited Edge Functions. Six decisions apply across the whole section; the per-screen notes below record only what a specific screen did differently.
>
> **The reads are column-grant-scoped, not just row-scoped.** RLS decides which *rows*; GRANTs decide which *columns*. Eight tables got a policy and an explicit column list, and eleven columns are deliberately withheld from `authenticated`: `trip.notes` and `trip.total_commission_cents`, `trip_component.cost_cents` and its commission and API fields, `document.storage_bucket`/`storage_key`/`checksum_sha256`, `conversation.agent_unread_count`, `message.is_internal_note` and `read_by_other_at`, `proposal.viewed_at`, `itinerary.version`. Selecting one of those raises 42501 rather than returning fewer columns — an accidental `select *` fails loudly instead of shipping the agency's economics to the traveler. `supabase/tests/rls_trip_graph.sql` asserts every one of them, as the client, as the co-traveler, as the agent and as anon.
>
> **Client writes go through Edge Functions, never PostgREST.** There is no write policy on any table in this section, so a browser `.insert()` would match nothing and return 204 — it would look like it worked. Four functions carry the writes: `trip-message`, `trip-document`, `trip-document-url` and `testimonial`. Each resolves the caller from the JWT, checks ownership explicitly (it runs on the service role, so RLS is checking nothing for it), and writes an `audit_event` per CLAUDE.md rule 3. "No such row" and "not yours" return the same 404 throughout, so ids cannot be enumerated.
>
> **Storage has exactly one door.** `document.storage_key` is outside the column grant and Storage is addressed *by key*, so a client who cannot read the key cannot form a request — which makes every `authenticated` policy on `storage.objects` unreachable. The bucket therefore has none, and `trip-document-url` is the only way in. That is not a web convenience: Compose Multiplatform has no server, so without it 2.2.6 and 2.2.11 could not open a file on a phone at all. Signing is on demand rather than per page load, because every signature writes an access record and a five-minute URL for a file nobody opened is a false entry on that trail.
>
> **Two new entities.** `payment_milestone` (Data-Model §9.5) and `testimonial` (§8.7), both documented before the migrations. The milestone is **a supplier payment schedule the client is kept informed about, not an invoice** — BRD §10.5 prohibits client-facing billing, so there is no merchant-of-record field, no "pay now", and no Stripe reference; the only client action near money stays §2.4's card *authorization*. `message_attachment` (§12.3) was also created, being the one P1 entity that had no migration.
>
> > **Amended 2026-10-16 — superseded in part.** §2.4's card authorization is retired. The
> > client's only actions near money are now a milestone's pay button, which opens the
> > SUPPLIER's own payment page (or a Travefy invoice that passes along supplier costs only),
> > and "I've paid", which only posts a message (§2.2.3). The milestone is still not an
> > invoice and Story-Tail is still never the merchant: no Stripe, and nothing is charged
> > through this app.
>
> **Every derived label lives in one table per stack, compared by CI.** Two of the seven trip-status labels are *derived* — the enum has no "Final payment due" and no "Traveling now" — so the mapping exists in `web/lib/trips/status.ts` and `domain/trip/TripStatus.kt` and nowhere else. Six such tables now cover status, documents, threads, memories, status changes and destinations; `.github/scripts/check_copy_parity.py` compares 293 messages across 26 modules on every CI run. Copy that a traveler reads must not differ between the browser and the phone, and nothing else would catch it.
>
> **§5's four states are shell infrastructure, not per-screen work.** Four states × eleven screens × two stacks is 88 hand-written states and exactly how they drift. Web uses route-level `loading`/`error` boundaries plus one primitive set in `web/components/client/states.tsx`; native uses a single `Loadable<T>` sealed interface. `Unauthorized` is not decoration — an agent's `platform_user.client_id` is NULL, so every policy predicate here evaluates NULL for them and returns zero rows, which without that state renders as the friendly "no trips yet" empty state. That reads as data loss.

#### 2.2.1 Client Dashboard / Home
**Purpose:** The client's landing page after login — surfaces what matters most right now.
**Primary elements:** Personalized greeting; upcoming-trip hero card (countdown, key dates, weather, "View Itinerary" CTA); trips-in-planning section; recent activity (proposal received, payment authorization requested, etc.); message preview; "Explore trips" CTA leading to self-guided search; brand-aligned visual treatment with hero image.
**Key actions:** Tap into upcoming trip; review pending actions; jump to messages; start a search.
**Entry points:** Post-login; bottom nav "Home" on mobile.
**Related screens:** Trip Detail, Itinerary Viewer, Messages Inbox, Search Landing.

> **Amended 2026-10-16.** "Payment authorization requested" is no longer a kind of activity,
> and the dashboard's "Authorize a card" CTA is removed on web, Android and iOS (§2.4 is
> retired). A trip with a payment coming up points to that trip's payment timeline (§2.2.3).

#### 2.2.2 All Trips List
**Purpose:** Single place to find any trip — current, future, or past.
**Primary elements:** Tabs or filters for "Upcoming", "In Planning", "Past", "Cancelled"; trip cards (hero image, destination, dates, traveler count, status badge); sort options (date, alpha); search field.
**Key actions:** Filter; sort; open trip detail.
**Entry points:** Dashboard "See all trips"; nav menu "My Trips".
**Related screens:** Trip Detail.


> Built September 2026. **The traveler count is on the card and the recent-activity feed is not.**
>
> §2.2.1 above names "recent activity (proposal received, payment authorization requested, etc.)" and a "message preview" among the dashboard's primary elements. The message preview is built. The activity feed is **not**, and nothing backs it: there is no activity or event table a client may read — `audit_event` is the agency's record and has no client policy, by design — so a feed would have to be assembled from heuristics over four other tables and would be wrong the first time two things happened in one minute. §2.6's notification centre is the right home for it.
>
> **The advisor card quotes Gyasi only.** `conversation.last_message_preview` is the last thing *anybody* said, so the card carries the sender and drops the quote when the traveler spoke last, keeping the reply-window line instead. Rendering it unconditionally attributed a traveler's own question to their advisor, in quote marks, under his name.

#### 2.2.3 Trip Detail / Overview
**Purpose:** Single-pane view of one trip, with quick access to itinerary, payments, documents, and messages.
**Primary elements:** Hero image; trip title; dates; travelers; current status; countdown (if upcoming); summary stats (nights, destinations, components); CTAs for Itinerary, Payments, Documents, Messages; agent contact card; trip notes from agent.
**Key actions:** Open itinerary; manage payments; view documents; message agent.
**Entry points:** Dashboard hero card; All Trips List; deep link from email.
**Related screens:** Itinerary Viewer, Card Authorization for Trip, Trip Document Library, Conversation Thread.

> **Amended 2026-10-16 — pay links on the payment timeline, and "I've paid" (Gyasi, by
> grilling; web, Android and iOS).** §2.4 is retired, so "manage payments" no longer means
> authorizing a card, and Card Authorization for Trip drops out of the Related screens
> above. The Payments tile now leads to the trip's **payment timeline** on this page, and
> the timeline gains two things. Story-Tail still never takes a payment and never charges a
> fee (BRD §10.5): the client pays each supplier directly, on the supplier's own site.
>
> **A pay button on a milestone that has a pay link.** The advisor can give each
> `payment_milestone` one optional link (§3.6.1): the supplier's own payment page, or a
> Travefy invoice link when the supplier has none. When a milestone has one, its row shows:
>
> - a button named from the milestone's label, such as **"Pay deposit"** or **"Pay final
>   balance"**, which opens the link in a new tab on the web and in the browser on Android
>   and iOS, never inside the app;
> - the link's site name, such as `royalcaribbean.com`, so the client can see where they are
>   going before they tap;
> - one calm line, for example *"Paid directly to Royal Caribbean on their secure site."*
>
> A paid or waived milestone shows no button. A milestone with no link shows no button and
> no empty space for one. Per Design-System §2: no countdowns, no "pay now" urgency, no red
> unless a supplier date has truly passed. The client can only read a link; they can never
> add or change one.
>
> **"I've paid", which only sends a message.** A milestone that is still open (scheduled or
> overdue) offers a quiet "I've paid" text button. Tapping it posts a message in the trip's
> thread (§2.2.7 / §2.6.2) for Gyasi to check, for example *"I've paid the deposit to Royal
> Caribbean."*, and then says *"Thanks. Gyasi will check and mark it paid."* It **never**
> changes the milestone. Only the advisor marks a payment paid (§3.6.5), once it is checked
> with the supplier. The message is sent through `trip-message`, the same audited path as any
> client message, so no new write path is added.
> If the note does not send, the page says so: *"That didn't send. Try again in a moment, or
> message Gyasi."* when the service is down, and *"That note didn't send. Please message your
> advisor to let them know you've paid."* when it was refused (for example, a label with a long
> number in it).

#### 2.2.4 Itinerary Viewer (Day-by-Day)
**Purpose:** Present the trip itinerary in the brand-aligned, day-by-day format.
**Primary elements:** Trip header (title, dates, travelers); day navigator (Day 1, Day 2, ...); for each day: date and label, morning/afternoon/evening blocks with activities, times, addresses, confirmation numbers, "Gyasi's Tip" callouts; important info section (insurance, emergency contacts, packing); "Download PDF" and "Share with co-traveler" CTAs.
**Key actions:** Navigate days; expand activity details; download PDF; share secure link.
**Entry points:** Trip Detail; dashboard hero CTA; mobile deep link.
**Related screens:** Itinerary Day Detail, Trip Document Library.

#### 2.2.5 Itinerary Day Detail
**Purpose:** Drill into a single day with extra detail (used heavily on mobile during travel).
**Primary elements:** Date and day label; full activity list with maps where applicable; weather forecast for the day; reservation confirmations; supplier contact buttons (call, message); offline indicator if cached.
**Key actions:** Tap address to open in maps; tap phone to call; mark activity as done (optional check-in feature).
**Entry points:** Itinerary Viewer day tap.
**Related screens:** Itinerary Viewer.

#### 2.2.6 Trip Document Library
**Purpose:** All documents associated with a trip in one place.
**Primary elements:** Document list grouped by type (Supplier confirmations, Passport copies, Visa, Insurance, Boarding passes, Photos); thumbnail or icon per doc; uploaded-by indicator (agent vs. client); upload CTA; download/share actions per doc.
**Key actions:** View document; download; upload new document; share document.
**Entry points:** Trip Detail.
**Related screens:** Document Upload, Trip Detail.


> Built September 2026, with three departures.
>
> **Uploading is not built; the CTA renders disabled with a reason.** `trip-document` signs the PUT, but the file picker (an `expect`/`actual` per platform), the progress state and the confirm step that replaces the placeholder `checksum_sha256` are the separate **Document Upload** screen this section already lists among its related screens. The checksum is stored as zeroes until that step exists — a checksum of the filename would look like a verified digest of content nobody has seen.
>
> **Per-document share is gone rather than disabled.** The share question was settled as PDF-only with the secure link deferred to §2.8, so there is no share of a single document to offer, and a dimmed control implies one is coming.
>
> **"Boarding passes" is not a group.** This section names six groups; there are ten `document_kind` values and the mapping is not one-to-one. Passports and visas share one drawer, because a traveler thinks of them as one. Boarding passes arrive as `supplier_confirmation` and are filed there — its own heading would always be empty. Four kinds never reach a client at all: `receipt`, `csv_import`, `pdf_proposal` and `other` are outside the read allowlist, and the `receipt` case is the reason that allowlist exists rather than a plain ownership test. `card_use_event.trip_id` is NOT NULL, so supplier-charge receipts are trip-scoped by construction, and an ownership-only policy would have handed the traveler exactly the agency economics withheld everywhere else in this section.

#### 2.2.7 Trip Messages / Conversation Thread (Per Trip)
**Purpose:** Trip-scoped conversation with the agent.
**Primary elements:** Thread header (trip name, agent); message bubbles (client + agent); attachment thumbnails; compose bar; typing indicator; read receipts.
**Key actions:** Send message; attach file/photo; tap suggested-reply chips.
**Entry points:** Trip Detail; Messages Inbox.
**Related screens:** Trip Detail, Messages Inbox.


> Built September 2026. **Two of the named primary elements are absent, both for want of something to build them on.**
>
> **The typing indicator needs Realtime presence.** There is no presence channel in this codebase and no column that could stand in. Faking it — showing a dot on a timer — would be inventing the other person's behaviour.
>
> **Read receipts would need `message.read_by_other_at`**, which is withheld from the client column grant on purpose: it tells a traveler exactly when Gyasi opened their message, and an advisor who reads at 11pm should not have that on the record for every client he has. `conversation.client_unread_count` *is* granted, and gives the traveler the half of the signal that is theirs — what they have not read.
>
> This screen and **2.6.2** are one component at two mounts, which is why nothing here reads from the trip beyond its title.

#### 2.2.8 Empty Trip Component States
**Purpose:** When parts of an itinerary are not yet populated.
**Primary elements:** Friendly empty-state messaging ("Your flights aren't booked yet — we'll add them here once confirmed"); CTA to ask the agent.
**Key actions:** Message agent.
**Entry points:** Itinerary Viewer where components are missing.
**Related screens:** Conversation Thread.

#### 2.2.9 Trip Status Change Notification View
**Purpose:** When the agent has updated a trip's status (proposal sent, booked, etc.), the client lands here from a notification.
**Primary elements:** Status banner; brief description of what changed; CTA to view the relevant section.
**Key actions:** View proposal / view updated itinerary / authorize payment.
**Entry points:** Push or email notification.
**Related screens:** Trip Detail, Itinerary Viewer, Card Authorization.

> **Amended 2026-10-16 — no "authorize payment".** §2.4 is retired, so this screen's
> "authorize payment" action and its Card Authorization link go away on web, Android and
> iOS. When a status change is about money, the CTA opens the trip's payment timeline
> (§2.2.3) instead.


> Built September 2026, as a **route rather than a sheet**, and saying rather less than the artboards do.
>
> **A route, not a sheet.** Both artboards draw this over a dimmed dashboard, which is right when a status changes while somebody is already in the app. But this section's own entry points are "push or email notification" — so the case that has to work is arriving *cold*, from a tap, on a device where the app was not running, and a sheet has nothing to arrive at. Web serves it at `/trips/[tripId]/update`; native pushes `AppRoute.TripUpdate`. The sheet presentation belongs to §2.6's notification centre.
>
> **Nothing in the schema records a status *diff*.** There is `trip.status` and `trip.status_changed_at`, and no history table. So the headline and the description are derived from the status the trip landed *on*, and every supporting fact is a real row rendered only when it exists — a *sent* proposal, a published itinerary, the next unpaid milestone. The artboard's "two room types to choose between" is said by nothing, because no column counts room options. Narrating a change we cannot see would put words in Gyasi's mouth on the one screen a traveler reaches without asking for it.
>
> **The timestamp is absolute, not relative.** The artboard says "STATUS UPDATED · 2 MIN AGO", which is true when the notification fires and a confident lie by the time somebody opens the email next morning.

#### 2.2.10 Trip Cancellation View
**Purpose:** When a trip has been cancelled, the client sees a cancellation summary with relevant next steps.
**Primary elements:** Cancellation banner; cancellation reason (if shared); refund/credit status; agent contact CTA; archived itinerary access.
**Key actions:** Message agent; view archived itinerary.
**Entry points:** Trip Detail for cancelled trips; notification.
**Related screens:** Conversation Thread.


> Built September 2026 as an **in-place variant of 2.2.3**, not as its own route — §4.4 calls it a "Pattern C variant" and that is what it is: the same hero and the same identity, with a cancellation summary where the tiles were, and the photograph desaturated. `/trips/[tripId]` for a cancelled trip *is* this screen, so a notification can still link straight to it.
>
> **It renders two client-visible columns and derives nothing.** Data-Model §21 reclassified `cancellation_reason` and `refund_status` as client-visible precisely so this screen could exist, and those two plus the status-change date are all it shows.
>
> The artboard also breaks out a cancellation *fee*, a refund *amount* and a future-trip *credit* with an expiry as separate labelled rows. **There are no columns for those.** `refund_status` is unconstrained `text`, so whatever the agent writes there is what a traveler reads — the seed's row is "Refunded $1,640 on Feb 12; $240 future-trip credit through Dec 2027", and the screen prints it verbatim. So the *numbers* do reach the screen; what does not exist is any structure behind them.
>
> That is a real weakness and worth naming rather than leaving to be discovered: money in a free-text status field cannot be formatted, cannot be localised, cannot be reconciled against `trip.total_paid_cents`, and cannot be reported on. It is also the one place in §2.2 where a figure a traveler sees is not `bigint` cents — CLAUDE.md rule 5 governs money *columns*, and this is prose that happens to contain money, which is exactly how that rule gets eroded. Structuring it means new columns and a Data-Model change, so it is deliberately **not** done here; the alternative considered and rejected was parsing the prose to reformat it, which would be worse than printing it.
>
> **The "Ready to plan again?" card was rewritten, not repointed.** The desktop artboard pushes — "Gyasi has 3 options for fall", a claim nothing backs — at somebody whose trip has just collapsed. §2.6's third tone check asks whether copy leaves room for rest.

#### 2.2.11 Past Trip Detail / Memory View
**Purpose:** A nostalgic, scaled-back trip detail for past trips that emphasizes memory and re-booking.
**Primary elements:** Trip recap card; uploaded photos; testimonial submission CTA; "Book a similar trip" CTA; archived itinerary access.
**Key actions:** Upload photos; submit testimonial; start a new search seeded with the past trip details.
**Entry points:** All Trips List → Past tab; dashboard "Past trips" section.
**Related screens:** Search Landing, Conversation Thread.


> Built September 2026, with its own route and three departures.
>
> **A route of its own**, unlike 2.2.10 above, and the asymmetry is deliberate. A cancelled trip is the overview with a different card; a past trip is a gallery and a note where the other has tiles and a payment timeline, which is what "nostalgic, scaled-back" in the purpose line describes. `/trips/[tripId]` redirects a completed trip here, and this screen redirects back if the trip is not actually past — a bookmarked URL should not show a memory view of a trip somebody is about to take.
>
> **The note from Gyasi leads, above the photos, on web as well as mobile.** The desktop artboard puts it in the right rail; the mobile one moves it first. Web follows the mobile artboard here because this screen exists for the feeling, and the emotional beat should not be the last thing a traveler scrolls past. It reads `itinerary.closing_note` in preference to `intro_note` — an intro note reads oddly in the past tense.
>
> **The photographs are not rendered from storage.** Each tile is the filename over the trip's own hero image and taps through to 2.2.6. Rendering the real objects would mean signing a URL per photograph on every page load — a five-minute URL and an access record each, for images nobody may look at. 2.2.6 is where a photograph gets opened, and it signs on demand.
>
> **"Book a similar trip" repoints at the thread.** §2.3 is Phase 2, so there is no search to seed with the past trip's details. "Gyasi still has your notes from this one" is both true and closer to what a traveler wants.
>
> **The testimonial is a reflection first.** The prompt is *"What did you carry home from this trip?"* — Design-System §2.4's framing — not a star widget, which is also why `rating` is nullable. A client can reach `draft` and `submitted` and no further state; approval and publication are agent actions arriving with §3.x, and the table's CHECK constraints refuse a `published_at` without an `approved_at` so a bug there fails loudly rather than quietly publishing somebody's words. Submitting is one-way: once it leaves `draft` the body is frozen, because Gyasi may already have read it.

---

### 2.3 Self-Guided Search

**Phase:** All screens in Section 2.3 are **Phase 2** per BRD Section 13.2. They depend on the travel API integrations (Amadeus, Hotelbeds, Viator) that ship in Phase 2 and on the Lead / SavedSearch / Favorite entities marked P2 in Data Model Section 4. They do not exist at MVP.

#### 2.3.1 Search Landing / Inspiration Hub
**Purpose:** Entry point for self-guided trip exploration.
**Primary elements:** Brand-aligned hero; primary search bar (destination, dates, travelers); curated inspiration tiles (Caribbean, Cruises, All-Inclusive, Family, Honeymoon, Hot Deals); recent searches; featured destinations.
**Key actions:** Start a search; tap an inspiration tile.
**Entry points:** Marketing site link; dashboard "Explore trips"; bottom nav "Search" on mobile.
**Related screens:** Search Form, Search Results.

#### 2.3.2 Search Form
**Purpose:** Capture the criteria for a self-guided search.
**Primary elements:** Destination (autocomplete, multi-select); trip type chips (Resort, Cruise, Tour, Custom); departure and return dates; flexible-date toggle; travelers (adults, children with ages); budget range slider; preferred trip style; "Search" CTA.
**Key actions:** Enter criteria; save search; submit.
**Entry points:** Search Landing; refining a search.
**Related screens:** Search Results.

#### 2.3.3 Search Results — Hotels & Resorts
**Purpose:** Display matching properties.
**Primary elements:** Filter rail (price, star rating, amenities, board basis, location); map/list toggle; property cards (hero image, name, price per night, amenities, "Gyasi's pick" badge where applicable); sort options.
**Key actions:** Filter; sort; favorite a property; open property detail; request quote.
**Entry points:** Search Form; refining filters.
**Related screens:** Property Detail, Quote Request, Favorites.

#### 2.3.4 Search Results — Cruises
**Purpose:** Display matching cruise itineraries.
**Primary elements:** Filter rail (cruise line, ship, ports, length, departure port); cruise cards (ship image, itinerary stops, dates, price from); sort.
**Key actions:** Filter; sort; favorite cruise; open cruise detail; request quote.
**Entry points:** Search Form.
**Related screens:** Cruise Detail, Quote Request, Favorites.

#### 2.3.5 Search Results — Flights
**Purpose:** Display matching flight options (display-only at MVP per BRD).
**Primary elements:** Filter rail (airline, stops, departure time, duration); flight cards (carrier, times, stops, price); sort.
**Key actions:** Favorite; request quote that includes a flight reference.
**Entry points:** Search Form when flights are part of the request.
**Related screens:** Quote Request.

#### 2.3.6 Search Results — Tours & Activities
**Purpose:** Browse tours/excursions for a destination.
**Primary elements:** Filter rail (price, duration, category); activity cards (image, title, duration, price, rating); sort.
**Key actions:** Favorite; open detail; add to a quote request.
**Entry points:** Search Landing → Tours; from a destination page.
**Related screens:** Tour Detail, Quote Request.

#### 2.3.7 Property / Cruise / Tour Detail
**Purpose:** Deep dive into a single search result.
**Primary elements:** Image gallery; description; amenities/features; itinerary (for cruise/tour) or room types (for property); guest reviews where available; pricing; "Favorite" toggle; "Request a Quote" CTA; "Message Gyasi" CTA.
**Key actions:** Favorite; request quote; message agent.
**Entry points:** Any search results screen.
**Related screens:** Quote Request, Conversation Thread, Favorites.

#### 2.3.8 Quote Request Form
**Purpose:** Convert a search/favorite into a trip in `inquiry` status for the agent.
**Phase note (2026-09-09):** this screen created a *lead* until BRD §6.5 was amended. It now
writes a Trip directly, which means it is reachable only by a signed-in client — the sign-up
gate (2.0.6) sits in front of it rather than beside it.
**Limit (2026-12-22):** at most 5 requests an hour and 20 a day per client (BRD §6.5). Past it the form shows the server's sentence and keeps what was typed.
**Primary elements:** Trip name (auto-suggested); destinations summary; dates; travelers; preferences notes; preferred contact method; budget confirmation; items to include from favorites; "Submit" CTA.
**Key actions:** Review pre-filled context; add notes; submit.
**Entry points:** Property Detail CTA; Favorites; Search Results "Request quote".
**Related screens:** Quote Request Confirmation.

#### 2.3.9 Quote Request Confirmation
**Purpose:** Confirm the quote request is in and set expectations.
**Primary elements:** Confirmation message; expected response time; agent contact card; CTA to message agent now or return to dashboard.
**Key actions:** Message agent; return to dashboard; start another search.
**Entry points:** Submission of Quote Request Form.
**Related screens:** Dashboard, Messages.

#### 2.3.10 Saved Searches & Favorites
**Purpose:** A single place for everything the client has bookmarked.
**Primary elements:** Tabs for "Saved Searches" and "Favorites"; cards for each; quick-action chips (re-run search, request quote, remove); empty state with prompts.
**Key actions:** Re-run search; request quote; remove favorite; group favorites by destination.
**Entry points:** Search Landing "Saved" link; account menu.
**Related screens:** Search Form, Quote Request, Property Detail.

---

### 2.4 Payment & Card Authorization (Retired 2026-10-16)

> **Amended 2026-10-16 — retired: the app never holds a card (Gyasi, by grilling).** All
> seven screens, 2.4.1 to 2.4.7, are retired on web, Android and iOS. The specs and the
> 2026-09-17 notes below stay only as a record of what was built and why. **Do not build
> from them.** Stripe never gives back a full card number, so the advisor could never use a
> stored card on a supplier's site; a vault that could show one costs far more than the
> business can carry. Clients now pay each supplier through a pay link on the trip's payment
> timeline (§2.2.3), and the advisor marks payments (§3.6). The four card tables
> (`payment_card`, `card_authorization`, `authorization_request`, `card_use_event`) are
> retired in Data-Model §9.1 to §9.4 and dropped; production held no rows in any of them.
>
> **Every door into this section goes away, on all three surfaces:**
>
> - the dashboard's "Authorize a card" CTA (§2.2.1);
> - the Trip Detail Payments tile's link to 2.4.3 (§2.2.3); the tile now leads to the
>   trip's payment timeline on the same page;
> - 2.2.9's "authorize payment" action;
> - 2.5.1's "Payment methods" row;
> - the web rail's **Wallet** destination (§6.1), which was this section's home.
>
> The `/wallet` routes and the Compose wallet screens are removed with them, not left
> disabled: a dimmed control says something is coming, and nothing is.

> **Amended 2026-09-17, as the section was built.** Six of the seven screens ship; **2.4.2 Add
> Card is deferred**, and with it the only thing in §2.4 that needs a Stripe account. The
> per-screen notes below record what changed and why. Three things this section's spec asked
> for are not built at all — a CSV export, an agent-notification preview, and the emailed
> authorization link — each for a reason recorded at its screen.
>
> **The payment tables were locked down before anything read them.** `payment_card`,
> `card_authorization`, `authorization_request` and `card_use_event` were created with RLS
> enabled and no policies, but they kept the schema-wide `SELECT` grant to `anon` and
> `authenticated` — covering `stripe_payment_method_id`, `stripe_customer_id` and
> `authorization_request.token_hash`. Nothing leaked, because zero policies fails closed. But
> the obvious first migration for 2.4.1 is a self-select policy, and adding one would have
> opened every granted column at once. `20260917090000_payment_domain_lockdown.sql` revokes
> them; `supabase/tests/rls_payment.sql` asserts a privilege *error* rather than an empty
> result, on both client roles, with real fixture rows behind it.
>
> **So every screen here reads through an Edge Function on the service role**, projecting a
> hand-written column list — never PostgREST, and never the two Stripe columns.
> `.claude/skills/rls-policy/SKILL.md` had already classified these tables service-role-only;
> this section is the first to need that ruling, and it holds.
>
> **`card_use_event.amount_cents` is reclassified.** `docs/Data-Model.md` §9.4 marks it
> *Internal*, the same class as the agent's `justification`. That cannot be right for this
> section: 2.4.5 exists to show a traveler what was charged to their own card, and BRD §10.3
> makes that transparency part of the SAQ A trust posture. BRD outranks the Data Model in
> CLAUDE.md's hierarchy, so the amount is the traveler's to see and §9.4 is amended to match.
> `justification` stays Internal — it is the agent's reason, written for the audit trail, not
> a line of prose the client was ever meant to read.

#### 2.4.1 My Cards / Payment Methods List
**Purpose:** Show the client every card they have authorized and its status.
**Primary elements:** Card list (brand + last 4, nickname, expiration, authorized trips, status); "Add a card" CTA; help text explaining what card storage is used for and what it is *not* used for (PCI-aware, trust-building); link to security policy.
**Key actions:** Add a card; view card detail; revoke card.
**Entry points:** Account menu "Payment Methods"; from a trip when an authorization is requested.
**Related screens:** Add Card, Card Authorization for Trip, Card Use History.

#### 2.4.2 Add Card Screen
**Purpose:** Tokenize a new card via Stripe Elements / native Stripe SDK.
**Primary elements:** Stripe-hosted card input (PAN, expiry, CVC, ZIP); cardholder name; optional nickname (e.g., "Personal Visa"); explicit consent checkbox stating the card is being stored for supplier payments only; PCI/trust messaging; "Save card" CTA.
**Key actions:** Submit card; cancel.
**Entry points:** My Cards "Add"; Card Authorization for Trip flow.
**Related screens:** My Cards, Card Authorization for Trip.

> **Deferred 2026-09-17. This is the only §2.4 screen not built, and it cannot be partially
> built.** `payment_card.stripe_payment_method_id` and `.stripe_customer_id` are both NOT
> NULL, so there is no version of this screen that produces a row without a real
> tokenization. There is no Stripe account, no publishable key, no secret key, no SDK on
> either stack and no payment Edge Function. 2.4.1's "Add a card" renders disabled with a
> reason, the way every §2.5 deferral does.
>
> **The desktop artboard must not be built as drawn.** `design/source-prototype/screens/
> client-payment.jsx` draws the card number as an ordinary first-party `<input>` with a
> security-code input beside it, under a "Secured by Stripe · PCI DSS · SAQ A" badge.
> CLAUDE.md requires every screen to be visually faithful to its prototype; this is the one
> place that rule is suspended, and the suspension is the point. Tech-Recommendations §4.6
> names receiving the card number in any call to our backend as one of the three things that
> moves the platform from SAQ A to SAQ D — an annual compliance cost in the tens of thousands
> against a stack that runs at $50–150/month. The mobile artboards drawn for this section show
> a hosted field instead, and record that as their first departure.
>
> **Two integration shapes, and the choice is not a detail.** Stripe Checkout in
> `mode: 'setup'` adds no package to either stack and so does not trip CLAUDE.md's
> security-review requirement for a payment-adjacent SDK; it is a redirect, so it departs
> further from the artboard. Elements plus the native Android and iOS SDKs matches the drawing
> and trips that requirement three times — and there is no review process, template or record
> anywhere in the repo today, so choosing it means creating one first.
>
> **Whichever is chosen, the Stripe call is pinned:** a `SetupIntent` with
> `usage: 'off_session'`, or a Checkout Session with `mode: 'setup'`. A `PaymentIntent`, a
> capturing SetupIntent, or Checkout in `mode: 'payment'` would be a BRD §10.5 violation
> inside the Stripe call rather than in the UI — where no amount of design review would catch
> it. Whatever builds this owes an assertion on that, not a comment.

#### 2.4.3 Card Authorization for Trip
**Purpose:** Bind a stored card to a specific trip with a spending limit.
**Primary elements:** Trip summary header; card picker (existing cards or "Add new"); spending limit input with suggested amounts; authorization expiry date (defaults to trip end + 7 days); explicit consent statement; "Authorize" CTA.
**Key actions:** Select card; set limit; consent and authorize.
**Entry points:** Trip Detail "Authorize a card"; notification from agent requesting authorization. (The emailed link is deferred — see below.)
**Related screens:** My Cards, Add Card, Trip Detail.

> **Amended 2026-09-17: the emailed link is not built, and the entry point above is narrowed
> to match.** `authorization_request` exists, with a `token_hash`, an `expires_at` and a
> `status` — the whole shape of a single-use emailed link. Nothing writes a row to it: the
> requesting side is the agent's (§3.x, unbuilt), and there is no transactional email
> anywhere in the stack. Building the consuming half against a table nothing populates would
> be a route that can only 404.
>
> That token is also why this section's first migration was a revoke rather than a policy:
> `authorization_request.token_hash` was readable by `anon`, which for a bearer secret is an
> authorization-bypass primitive rather than a disclosure.
>
> **The screen ships reached from the trip**, which is the entry point that works today, and
> binds an existing card to a trip with a limit and an expiry. Authorizing a card the traveler
> has not added yet is not reachable while 2.4.2 is deferred; the picker says so rather than
> offering an "Add new" branch that dead-ends.
>
> **The consent text is frozen into `card_authorization.consent_payload` and therefore has to
> be true when it is written.** The prototype's mandate promises "I'll be notified every time
> the card is used". No dispatcher exists — no transactional email, no push, and
> `notification_preference` is read and written by nothing. A stored consent record containing
> an undeliverable term is a compliance artifact, not a copy nit, so the notification clause
> is cut from the mandate rather than shipped and quietly unhonoured. It returns with the
> notification pass, as a new consent version.

#### 2.4.4 Card Authorization Confirmation
**Purpose:** Confirm a card has been authorized for a trip.
**Primary elements:** Success indicator; summary of authorization (card last 4, trip, limit, expiry); "View authorization activity" link; "Done" CTA.
**Key actions:** View activity; return to trip.
**Entry points:** Submission of Card Authorization for Trip.
**Related screens:** Trip Detail, Card Use History.

#### 2.4.5 Card Use History / Activity
**Purpose:** Transparent record of every time a stored card was used by the advisor.
**Primary elements:** Timeline of events (date, agent, supplier, amount, note); filter by card or by trip. (CSV export is deferred — see below.)
**Key actions:** Filter; tap event for detail.
**Entry points:** My Cards card detail; Trip Detail "Payment activity".
**Related screens:** Card Use Detail.

> **Amended 2026-09-17: CSV export is cut, not postponed with a disabled button.** It is the
> one surface in §2.4 that would persist this data outside the platform, where no revocation
> reaches it and no audit follows it. A naive implementation — select the rows, join to
> `payment_card` for "visa ••••4242", write the file — carries both Stripe tokens onto a
> device. There is no export precedent anywhere in the repo to copy, so there is nothing to
> follow safely. If it is ever built it is a server-side function with a hand-written column
> allowlist, audited as a bulk export per Data-Model §18.3 — which is a feature with its own
> design, not a button on this screen.
>
> **The timeline is real but currently fixture-fed.** Nothing writes `card_use_event`: the
> producing surface is the agent's reveal-and-record flow in §3.6, unbuilt. The screen is
> built, and `supabase/seed.sql` carries three events so it can be reviewed against something.
> This is the §2.5 precedent — say plainly what is not live rather than withhold the screen.
>
> **`amount_cents` is shown.** Data-Model §9.4 classified it Internal; see the section note
> above for why BRD §10.3 wins that conflict. `justification` is **not** shown — it is the
> agent's own reason, written for the audit trail. The supplier name comes from
> `supplier_name_snapshot`, never from a join: a supplier renamed later must not silently
> rewrite a traveler's history, and a portal booking names a merchant that has no `supplier`
> row at all.

#### 2.4.6 Card Use Detail / Event Detail
**Purpose:** Drill into a single card-use event.
**Primary elements:** Full event metadata; agent who used the card; supplier; amount; trip context; note from agent; option to flag as unfamiliar.
**Key actions:** Flag as unfamiliar; message agent.
**Entry points:** Card Use History timeline tap.
**Related screens:** Conversation Thread.

> **Amended 2026-09-17. "Flag as unfamiliar" renders disabled with a reason, and the blocker
> is a contradiction in the Data Model rather than missing code.** §9.4 says of
> `card_use_event`: "**Append-only:** no UPDATE, no DELETE" — and in the same table defines
> `client_flag_status` with three values, `not_flagged`, `flagged`, `resolved`, which only a
> sequence of UPDATEs can produce. The table's own DDL comment and
> `.claude/skills/rls-policy/SKILL.md` both repeat the append-only rule. One of the two has to
> give, and which one is a ruling, not an implementation detail: either a separate append-only
> `card_use_flag` table, or an explicit narrowing of the append-only claim to exclude the two
> flag columns. Writing an UPDATE against a ledger three documents call append-only is not a
> decision a screen build gets to make quietly.
>
> Both flag columns are also classified *Internal*, which cannot be right either — a traveler
> who flags their own charge and then cannot see that they flagged it has been given a button
> that appears to do nothing. That goes with the same ruling.
>
> **"Message agent" works** and goes to §2.6.2, which is built.
>
> **The receipt attachment is not shown, and that is a deliberate existing decision rather
> than an omission.** `card_use_event.receipt_document_id` FKs into `document`, but
> `document_self_select`'s kind allowlist excludes `receipt` on purpose
> (`20260907031255_trip_read_policies.sql`): a supplier receipt discloses what the agency
> actually paid, immediately after `cost_cents` and `total_commission_cents` were withheld to
> prevent exactly that. Reversing it is a margin decision for the business, not a screen fix.

#### 2.4.7 Revoke Card Authorization Confirmation
**Purpose:** Final confirmation before revoking a stored card or its trip authorization.
**Primary elements:** Plain-language explanation of what revoking will do (and not do — does not affect already-completed supplier charges); list of trips currently using the card; "Revoke" CTA; cancel link. (The agent-notification preview is deferred — see below.)
**Key actions:** Revoke; cancel.
**Entry points:** My Cards; Card Authorization for Trip edit.
**Related screens:** My Cards, Trip Detail.

> **Amended 2026-09-17: this screen revokes an AUTHORIZATION, not a card, and the distinction
> is the whole amendment.**
>
> Revoking a `card_authorization` is a local row and a local truth: the agent may no longer
> charge that card for that trip, and setting `status = 'revoked'` makes it so. That ships.
>
> Revoking a `payment_card` is not local. With no Stripe integration, setting
> `status = 'revoked'` in Postgres leaves the `PaymentMethod` live in Stripe's vault while
> this screen tells the traveler the card is gone. Data-Model §18.5 expects the Stripe
> Customer to be deleted on erasure; the local half alone is a broken promise, and a broken
> promise about a stored card is worse than an absent button. Card-level revocation arrives
> with 2.4.2's Stripe integration, in the same change that can actually detach the
> PaymentMethod. Until then 2.4.1 offers "Remove authorization" per trip and says why the card
> itself cannot be removed yet.
>
> **The agent-notification preview is cut.** It previews an email nothing sends. The revoke
> still writes its `audit_event`, so the agent's own surface will show it when §3.x reads that
> trail — the record exists, the message does not.
>
> **The "does not affect already-completed supplier charges" language is kept exactly**, and
> the prototype's phrasing for it is already correct BRD §10.5 wording: a charge that has
> settled with a supplier is between the traveler and that supplier, and Story-Tail is not the
> merchant of record and cannot reverse it.

---

### 2.5 Account & Profile

> **Built on both stacks 2026-09-10.** Ten of the eleven screens are implemented on web
> (`web/app/(client)/account/`, plus `/documents` for 2.5.4) and on mobile
> (`mobile/.../ui/screens/account/`); 2.5.5 Document Upload is the one that is not, because
> there is no account-scoped upload door — see its own note. The copy is pinned across the
> two stacks by `.github/scripts/check_copy_parity.py`.
>
> Eleven mobile frames (`design/source-prototype/screens/client-account-mobile.jsx`) joined
> the existing desktop ones in the design project first, following the section's 1:1 parity
> convention. The per-screen notes below record what the artboards departed from and why.
>
> **What is real and what is not** is recorded per screen. In short: 2.5.2 and 2.5.3 write
> (through the wizard's own Edge Functions, minus the `advance` flag); 2.5.1, 2.5.4, 2.5.7,
> 2.5.8, 2.5.9 and 2.5.11 read; 2.5.6 is a placeholder with nothing to switch; and 2.5.10's
> confirmation is inert because nothing writes to `account`.
>
> **Amendments in this pass are corrections, not scope cuts.** Each one removes something the
> spec promised that the platform cannot currently deliver — an OCR service, a geo-IP
> resolver, an SMS channel, a notification dispatcher, a retention scrubber, tracking toggles
> over nothing. CLAUDE.md's document hierarchy is why they land here first: the doc moves
> before the code, so that a builder reading this section is not told to build something that
> cannot exist. Where the gap is a missing *decision* rather than a missing feature, the note
> says so and names who owns it.
>
> **Three cross-cutting facts the per-screen notes assume.** First, this section inherits
> §2.2's security model wholesale: RLS decides rows, GRANTs decide columns, and client writes
> go through audited Edge Functions rather than PostgREST, because no table here has a write
> policy and a browser `.insert()` would return 204 and change nothing. Second, Storage still
> has exactly one door — `trip-document-url` — and it signs on demand, which is why neither
> 2.5.4 nor 2.6.2 renders thumbnails. Third, `session`, `mfa_device` and `auth_event` are
> shadow tables that **nothing writes**; Data-Model §5.1.1 says not to double-implement what
> GoTrue owns, so 2.5.7 reads GoTrue rather than growing policies on empty tables.
>
> **Card and payment surfaces are phase-leaked three different ways**, because the right
> treatment differs by shape: a destination or a switch renders disabled with a reason
> (2.5.1's Payment methods row, 2.5.6's payment category); a clause inside a paragraph is cut
> rather than greyed (2.5.9); and a consequence is stated plainly because it is true whether
> or not §2.4 has shipped (2.5.10's "any saved card stops being usable"). At the time this
> was written the §2.2 artboard's live "Authorize a card · $4,180 due" CTA looked like the
> thing out of step with the built app, and it was raised with the designer 2026-09-10.
>
> **Resolved 2026-09-17, the other way: the artboard was right.** §2.4 shipped, and every one
> of those CTAs went live with it — the dashboard's, the Trip Detail Payments tile, and
> 2.2.9's — all pointing at 2.4.3 for the trip in hand. 2.5.1's "Payment methods" row now
> opens 2.4.1. `authorizeCardComingSoon` and `authorizeDeferred` are deleted from both stacks
> and from the parity map rather than left unreferenced, where the next reader would take
> them for live copy. Only 2.5.6's payment-notification category is still disabled, and for
> its own reason — no dispatcher exists — not because §2.4 is missing.
>
> > **Amended 2026-10-16 — §2.4 retired, so this reverses again.** Every CTA named above (the
> > dashboard's, the Trip Detail Payments tile's link to 2.4.3, 2.2.9's) and 2.5.1's "Payment
> > methods" row are removed on web, Android and iOS, not disabled: there is no card screen
> > left to point at. In this section that means: 2.5.1 loses the row; 2.5.6's
> > `payment_authorization` and `card_use` categories have nothing left to send (whether
> > they are dropped or folded into another is settled when 2.5.6 is built; a payment link
> > from Gyasi already arrives as a message); 2.5.10's closure warning drops "stored cards
> > stop being usable", since none are stored; and 2.5.11's two held card questions are
> > dropped, not restored. 2.1.6's "once they store a payment card" prompt goes the same way.

#### 2.5.1 Account Overview / My Account
**Purpose:** Hub for everything related to the client's account.
**Primary elements:** Profile summary card; navigation tiles for Personal Info, Travel Preferences, Travel Documents, Notifications, Security, Connected Accounts, Privacy, Help & Support; sign out.
**Key actions:** Navigate to any sub-screen; sign out.
**Entry points:** Account tab (mobile) / Account on the nav rail (web).
**Related screens:** All account sub-screens.

> **Amended 2026-09-10.** This screen is the **root of the Account tab**, not a pushed route,
> so it is the only §2.5 frame carrying the bottom bar — and it is the one place in the app
> that owns **sign out**, which `states.tsx`'s `UnauthorizedState` currently notes has no home.
> Per §4.4 it is Pattern **D variant**: a grid of tiles on tablet/web, a grouped list on
> mobile.
>
> **Two elements the prototype drew have no backing and are not part of this screen.** The
> "Member ID · STA-5839" chip has no column anywhere — inventing a customer number is a
> support burden, not a feature. And the avatar is **initials**, not a photograph:
> `web/lib/images.ts` has no avatar entries at all, though `platform_user.avatar_url` exists
> for the day a client uploads one.
>
> **Row subtitles state what is inside, in data** ("Name, email, phone, address"; "4 files ·
> 1 expiring soon") rather than describing the screen ("Manage your notification
> preferences"). Any count shown here must agree with its destination screen.

#### 2.5.2 Personal Info Edit
**Purpose:** Edit name, email, phone, mailing address, date of birth, emergency contact.
**Primary elements:** Form fields; "Save" CTA; "Cancel" link; sensitive field warnings (email change requires verification).
**Key actions:** Update fields; save.
**Entry points:** Account Overview.
**Related screens:** Email Verification (if email changed).

> **Amended 2026-09-10: the email change needs a trigger that does not exist yet.** Changing
> an email is GoTrue's (`supabase.auth.updateUser({ email })`), not a column write — but
> `auth_bridge` has triggers only for `AFTER INSERT ON auth.users` and `AFTER UPDATE OF
> email_confirmed_at`. **Nothing fires on `AFTER UPDATE OF email`,** so a confirmed change
> updates `auth.users.email` and leaves `account.email` stale. That is not cosmetic:
> `account.email` is what the agent's CRM shows, and `handle_user_email_confirmed()` matches
> a pre-created client on it — so the next person to register the old address could be adopted
> onto the wrong client row. A mirroring trigger ships with this screen. It should update
> `client.email` only when that still equals the old account email, since a pre-created client
> may carry an address the agent set deliberately.
>
> *(2026-12-22)* `handle_user_email_changed()` now fires there and clears the password,
> the sessions and any sign-in linked from another provider (Data-Model §5.1.1). It does not mirror the address: that part is still owed.
>
> **Reuse 2.1.10 rather than growing a second rule set.** This screen is the same fields as
> Profile Completion plus DOB and emergency contact, and `onboarding-profile` already gates
> its wizard advance behind `advance === true` — so it takes the write with `advance` omitted.
> The 2.1.10 notes above already settle the shape of the mailing address (six structured
> fields, not one line), phone normalisation (E.164), and the passport number. All of it
> applies here unchanged. What this screen must **not** send that function is the email
> address: a function writing `account.email` directly would leave the login and the record
> disagreeing, which is the very divergence the trigger above exists to prevent.

#### 2.5.3 Travel Preferences Edit
**Purpose:** Edit the preferences captured during onboarding.
**Primary elements:** Same fields as Travel Preferences Capture; "Save" CTA.
**Key actions:** Update; save.
**Entry points:** Account Overview.
**Related screens:** Dashboard.

#### 2.5.4 Travel Documents
**Purpose:** Manage uploaded travel documents (passport, visa, insurance certificate).
**Primary elements:** Document list; expiration warnings; "Upload" CTA; per-document actions (view, send to Gyasi, remove).
**Key actions:** Upload; view; send to Gyasi; remove.
**Entry points:** Account Overview; Trip Document Library.
**Related screens:** Document Upload.

> **Amended 2026-09-10: "share securely" becomes "send to Gyasi", and the secure link stays
> deferred to §2.8.** §2.2.6 already removed share-with-co-traveler rather than disabling it,
> and §7's open question about account-less co-traveler access belongs with Group Trip
> Coordination. At MVP the only recipient a passport has is the advisor, so the action
> resolves to attaching it to a message — which `trip-message` already supports and already
> filters `attachmentDocumentIds` to documents the caller owns. That is a real action on a
> path that exists, rather than a link nobody can issue.
>
> **"Delete" is an archive.** `document.archived_at` is the mechanism; rows are not removed,
> because `card_use_event.receipt_document_id` and `commission_import.document_id` reference
> them. The label says "remove" and the copy should not promise erasure.
>
> **Thumbnails are not free.** Storage is addressed by key, `document.storage_key` is outside
> the client column grant, and `trip-document-url` signs **on demand** precisely so that a
> five-minute URL for a file nobody opened is not a false entry on the access trail. A grid
> of thumbnails would sign every document and write an access record per document per page
> load. The list shows a type badge and the filename; a signature happens when a document is
> opened. Same reasoning §2.2.11 used to leave its photographs unrendered.
>
> **THE BLOCKER ON THIS SCREEN: there is no account-scoped upload door, so "Upload" renders
> disabled with a reason until one exists.** The *model* supports an account-level document —
> `document.trip_id` is nullable, and both read paths already handle a trip-less row
> (`document_self_select` matches `client_id = … OR trip_id IN (…)`, and `trip-document-url`
> tests `client_id` before it ever consults `trip_id`). It is the **write** door that is
> trip-only. `trip-document` demands a `tripId`, proves ownership of it, derives the object
> key as `trips/<tripId>/<documentId>.<ext>`, and stamps `trip_id` on the row — and it is the
> **only** insert into `document` anywhere in the repo. `document` has a SELECT policy and no
> INSERT policy, so a PostgREST insert matches nothing, and the bucket carries no
> `authenticated` policies either. A passport that belongs to a person rather than to one
> trip therefore cannot be created from anywhere today.
>
> **A trip picker is a stopgap, not the fix**, and it fails the very client this screen exists
> for. `20260903190707_onboarding_schema.sql` dropped NOT NULL from
> `travel_document.document_id` precisely for the just-onboarded traveler — "Null means 'we
> have the details, not the scan'" — who may have no trip to pick at all. Filing their
> passport under whichever trip they happen to have also drops it into that trip's §2.2.6
> library, where it does not belong.
>
> **What the account-scoped door must add:** a `tripId`-free variant that keys the object
> outside the `trips/` prefix (`clients/<clientId>/…`), leaves `trip_id` null, and links the
> new row onto `travel_document.document_id` — **a column nothing writes today**, so the
> details captured at 2.1.10 and a scan uploaded here are currently two unrelated rows. This
> is a *separate* gap from the missing confirm step at 2.5.5: that one completes an upload
> that started; this one is about an upload that cannot start.

#### 2.5.5 Document Upload / Camera Capture
**Purpose:** Upload a new document, from device file picker or (mobile) camera.
**Primary elements:** Document type picker; file picker / camera shutter; preview; hand-entered fields (expiry, issuing country); "Save" CTA.
**Key actions:** Capture or pick; enter the details; save.
**Entry points:** Trip Document Library "Upload" (2.2.6). The Travel Documents (2.5.4) entry waits on an account-scoped upload endpoint — see the blocker recorded at 2.5.4.
**Related screens:** Travel Documents, Trip Document Library.

> **Amended 2026-09-10: no OCR, and two capture fields rather than three.** The line above
> read "OCR-extracted fields (expiry, document number — editable)" and "review extracted
> fields". There is no OCR service anywhere in the stack, none is specified in the BRD, and
> adding one would be a new third-party SDK processing passport images — which CLAUDE.md
> requires a security review for. Nothing can pre-fill anything, so the fields are entered by
> hand and the screen says so.
>
> **The document NUMBER is not collected here either**, for the reason 2.1.10 already
> records above: Data-Model §18.2 requires `travel_document.document_number_encrypted` to be
> encrypted under a backend-held key, there is no crypto helper in
> `supabase/functions/_shared/` and no key management, and `onboarding-profile` refuses a
> `passport.number` key loudly rather than storing one unprotected. Drawing the field on a
> second screen would invite exactly the write that function declines. It returns with the
> encryption pass, on both screens at once. The desktop artboard's "Name (OCR)" is dropped
> outright — `travel_document` has no name column, and the holder's name is already on
> `client` / `companion`.
>
> **The stated file constraints were wrong twice.** The prototype says "JPG, PNG, PDF · up to
> 10 MB". `supabase/functions/_shared/trip.ts` allows `application/pdf`, `image/jpeg`,
> `image/png`, **`image/heic`** and `image/webp`, with `MAX_UPLOAD_BYTES = 52_428_800` — **50
> MiB**, matching the bucket's `file_size_limit`. HEIC is what an iPhone camera produces by
> default, so omitting it told the exact user this camera-first screen exists for that their
> photos would be rejected.
>
> **Upload is a two-step write and the second step is unbuilt.** `trip-document` registers
> the row and signs an upload URL, but its own header records that it does not confirm the
> upload: `checksum_sha256` is written as 32 zero bytes because the digest cannot be known
> before the bytes arrive. This screen owns the confirm step — a `document-confirm` function
> that hashes the object server-side and flips a pending state. A client-supplied checksum is
> not acceptable: it would be a digest of whatever the client says, which is worse than a
> visible placeholder because it looks verified.
>
> **"Save" cannot yet file the details beside the file.** It can register the document, but
> **nothing in the repo ever writes `travel_document.document_id`** — the only insert into
> `travel_document` at all is `onboarding-profile`, writing the traveler's own passport row
> from 2.1.10. So the metadata captured during onboarding and a scan uploaded here stay two
> unrelated rows, and this screen's expiry and issuing-country fields have nowhere to land on
> an existing record. Linking them is part of the same pass as 2.5.4's account-scoped door.

#### 2.5.6 Notification Preferences
**Purpose:** Control which notifications are sent and through which channels.
**Primary elements:** Channel-by-category matrix (email, push) for the eight categories below; "Save" CTA.
**Key actions:** Toggle per channel/category; save.
**Entry points:** Account Overview.
**Related screens:** Dashboard.

> **Amended 2026-09-10, and this screen needs a decision before it is built.** Three changes,
> plus one open question that is not ours to settle.
>
> **The categories are eight, reconciled against BRD §6.6.** This line named five (Trip
> Updates, Payment Activity, Messages, Pre-Trip Reminders, Marketing/Deals). BRD §6.6 names
> seven outbound kinds — trip status changes, itinerary updates, payment authorizations
> needed, payment activity on stored cards, pre-trip reminders, post-trip follow-ups,
> marketing — and in-app messaging makes eight. The five collapsed two pairs and dropped
> post-trip follow-ups entirely. The BRD is the higher authority, so the set is:
> `trip_status`, `itinerary_change`, `payment_authorization`, `card_use`,
> `pre_trip_reminder`, `post_trip`, `messages`, `marketing`.
>
> **SMS is removed as a channel.** BRD §6.6 says "(email and push)" and never mentions SMS.
> `[auth.sms]` in `supabase/config.toml` has `enable_signup = false` and
> `enable_confirmations = false`, there is no SMS provider anywhere in the repo, and
> `web/app/(auth)/mfa/setup/actions.ts` already records that SMS-as-a-backup-factor is off
> for the same reason. A third column over nothing is a switch that cannot do anything.
>
> **The master toggle is removed.** It was listed as a primary element and neither artboard
> drew one. A single switch that silences everything is at odds with this screen's own
> promise that trip-critical alerts still reach you — it would either lie, or need a
> published exception list nobody has specified. If it comes back it needs that list first.
>
> **THE OPEN QUESTION, and the reason this screen should not ship as drawn: nothing delivers
> a notification today.** There is no dispatcher, no transactional email sender, no FCM or
> APNs wiring anywhere in the repo — the only `firebase` reference in `supabase/config.toml`
> is `[auth.third_party.firebase]`, an identity provider, not messaging. `notification_
> preference` is read and written by exactly nothing. So the screen as specified stores
> preferences that no code consults, which is the trap the disabled §2.4 CTAs exist to avoid.
> Either the delivery path lands with this screen, or the screen ships stating plainly which
> channels are live — and at present that is none of them.
>
> Two mechanical requirements when it is built: `notification_preference.user_id` is the
> primary key and **no path creates a row**, so this screen needs an upsert and
> `handle_new_user()` needs to seed one (2.1.14's deferred control, above, is waiting on
> exactly that); and `channels` is schemaless `jsonb`, so a mistyped category key writes
> cleanly and renders a toggle that will never control anything — it needs the same closed
> vocabulary CHECK that `travel_preference` got.

#### 2.5.7 Security Settings
**Purpose:** Manage password, MFA, and active sessions.
**Primary elements:** Change password section (email accounts only); MFA status with enable/disable; active sessions list with device, last-active, "this device" marker, and "Sign out" per session; sign-out-of-all-devices button.
**Key actions:** Change password; enroll/disable MFA; sign out a session.
**Entry points:** Account Overview.
**Related screens:** MFA Setup, Login, Connected Accounts.

> **Amended 2026-09-10.** Three of the elements listed above cannot be rendered honestly, and
> one assumed every account has a password.
>
> **Session LOCATION is removed.** `auth.sessions` holds an `ip`, and nothing resolves an IP
> to a place — there is no geo-IP service in the repo and `session.ip_country` has no writer.
> The prototype's "Miami, FL" and "Atlanta, GA · suspicious?" are invented, and the question
> mark is the design admitting it. The row shows device, when it was last used, whether it is
> the one you are holding, and a way out.
>
> **The "suspicious-activity log" is removed, not deferred-with-a-placeholder.** `auth_event`
> exists in the schema and **nothing has ever written a row to it** — no login path, no Edge
> Function. `audit_event` is the agency's record and §2.2 deliberately gave clients no policy
> on it, which is the same reason 2.2.1's activity feed was dropped. A panel that would
> always be empty is worse than its absence. It returns if and when login starts writing
> `auth_event`, which is an open item from the bootstrap.
>
> **"Trusted" is not a status we hold.** The prototype chips a session as Trusted; what that
> would mean is "has a current session", which is what every row in the list already means.
>
> **The password section is conditional on `auth_provider = 'email'`.** The enum is
> `('email','google','apple')` (`apple` is unused, see 2.5.8), and an account that signs in
> through a provider has no password: "Last changed
> 14 March" is a fabrication for them and "Change password" leads nowhere. Those accounts get
> a "How you sign in" card pointing at Connected Accounts instead. This is the same hole
> 2.5.10 closes by confirming with a typed email rather than a password — it has to be closed
> on both screens.
>
> **`session` and `mfa_device` are shadow tables and should stay empty.** Data-Model §5.1.1
> says not to double-implement what GoTrue owns, and nothing writes either table. MFA shipped
> GoTrue-native (`supabase.auth.mfa.*` in `web/app/(auth)/mfa/setup/actions.ts`), so this
> screen reads `auth.mfa_factors` and `auth.sessions` through a service-role Edge Function
> rather than growing policies on two empty tables. **Backup codes are not offered** — that
> same file records that Supabase has no backup-code factor and a home-grown one could not be
> trusted — and no authenticator vendor is named, because any TOTP app works.
>
> Note `secure_password_change` is currently `false` in `supabase/config.toml`, so a stolen
> session can change a password without reauthentication. Turning it on is a one-line change
> with a real UX consequence, so it is a decision for this screen rather than a cleanup.

#### 2.5.8 Connected Accounts
**Purpose:** Manage social login linkages.
**Primary elements:** Google account link state; connect/disconnect actions.
**Key actions:** Connect; disconnect.
**Entry points:** Account Overview, Security Settings.
**Related screens:** Login.

> **Amended 2026-12-23: Google only.** Gyasi ruled that Sign in with Apple will not be added, so
> the Apple row is gone and this line is the authority. `auth_provider` keeps its `apple` value,
> unused (Data-Model §5.1). If a stored account ever carries it, the screens still draw, and say
> "another account" rather than naming a provider we do not offer. The desktop artboard also
> adds a Facebook row marked "Not connected · available", which is not a provider we have and
> reads as one call away; it is dropped too.
>
> **The real hazard here is a permanent lockout, and the screen must refuse it server-side.**
> Disconnecting the last identity on an account with no password (any `auth_provider` other
> than `email`) leaves no way back in. The refusal belongs in an Edge Function, not in a disabled
> button and not in a reliance on GoTrue's own guard. This is the same OAuth-shaped gap 2.5.7
> closes on the password card and 2.5.10 closes on its confirmation field — three screens,
> one assumption to stop making.
>
> **Connected accounts are `auth.identities`,** reached via `supabase.auth.getUserIdentities()`.
> Neither `session` nor `mfa_device` is involved, and neither should grow a policy for this
> screen.

#### 2.5.9 Privacy & Data Export
**Purpose:** Honor data-rights requirements (CCPA where applicable).
**Primary elements:** "Download my data" CTA; explanation of what is included; data export status indicator; a statement of what we do not track.
**Key actions:** Request data export.
**Entry points:** Account Overview.
**Related screens:** Account Overview, Account Closure.

> **Amended 2026-09-10: the tracking toggles are replaced by a statement.** The screen listed
> "cookie/tracking preferences" and the prototype drew Essential / Analytics / Marketing
> switches. There is no analytics script, tag manager or advertising pixel anywhere in
> `web/` — and `web/content/public/legal/cookies.ts` already tells people in writing that
> "We do not use advertising cookies or third-party trackers on the app subdomain." Switches
> over nothing are a control that lies, and they contradicted a shipped legal page. One true
> sentence is the stronger privacy position; the toggles return the day a tracker does.
>
> **Amended 2026-10-10: the website now counts page views.** Vercel Web Analytics runs on the
> public pages and the traveler portal (never `/agent/*`). It sets no cookies, does not follow
> anyone across sites, and `web/lib/analytics.ts` swaps record ids for `[id]` and strips query
> strings and the hash before anything leaves the browser. The native app runs no analytics. So the statement changed
> rather than the screen: it now says we run no advertising or cross-site trackers and that
> the website counts page views anonymously, and `cookies.ts` says "cross-site trackers" and
> lists the count. The toggles are still out. Whether an anonymous, cookieless count should
> get an opt-out switch is an open question, not a settled no.
>
> **Amended 2026-10-15: Google Analytics, opt-in, and the Analytics switch is back.** The
> website now also runs Google Analytics through Firebase (`components/FirebaseAnalytics.tsx`),
> web only. It sets cookies, so it waits for a yes: a banner asks once
> (`components/AnalyticsConsentBanner.tsx`, not in the design project), and this screen draws
> the artboard's **Analytics** row as a switch over the same stored answer
> (`lib/analytics-consent.ts`). Essential and Marketing stay out: one is not a choice and the
> other does not exist. Nothing is downloaded from Google before a yes; Google gets the same
> redacted URL Vercel does (`redactAnalyticsUrl`), never `/agent/*`, with Google signals and ad
> personalization off; turning it off deletes the `_ga` cookies. With no
> `NEXT_PUBLIC_FIREBASE_*` config the banner and switch do not render. The statement stays,
> reworded to be true on both the website and the app, which still runs no analytics; the
> cookieless Vercel count still has no switch.
>
> **The export cannot include the document-access trail.** Every signature from
> `trip-document-url` writes an `audit_event` (`document.url_signed`), but `audit_event` is
> the agency's table and §2.2 deliberately gave clients no policy on it. Naming it in the
> export would promise data the client has no path to. The export covers profile, trips,
> documents and messages.
>
> **This needs an entity that does not exist.** There is nowhere to read an export status
> from, and reading it out of `audit_event` would mean giving clients a policy on it — the
> side door §2.2 refused. A small `data_export_request` (id, account_id, requested_at,
> status, document_id, expires_at) belongs in Data-Model §18.5 **before** this screen is
> built. The export pipeline itself is not P1; the entity is what lets the screen say
> "requested 14 March, we'll email you" instead of a button that does nothing.

#### 2.5.10 Account Closure
**Purpose:** Deactivate the account. Records are retained and personal identifiers anonymized; nothing is hard-deleted.
**Primary elements:** Warning about what closure will do (trips archived, stored cards stop being usable, booking and tax records retained with PII anonymized); reason field (optional); type-your-email confirmation; "Close my account" CTA; final confirmation.
**Key actions:** Close account.
**Entry points:** Privacy & Data Export.
**Related screens:** Login (after closure), Conversation Thread.

> **Amended 2026-09-10.** Three changes, one of which is a blocker on building the screen.
>
> **Confirmation is a typed email address, not a password re-entry.** An account that signs in
> through a provider (Google; Apple was ruled out 2026-12-23) has no password, and the password
> field is a wall those accounts cannot pass. Typing your own address works for every account
> shape, and the server pairs it with a recent-auth check on the first-factor timestamp.
>
> **No specific anonymization window on screen until a scrubber exists.** Data-Model §18.5
> describes a 30-day window, but **nothing implements it** — no migration, no `pg_cron`
> entry, no Edge Function anywhere under `supabase/`. A dated retention promise on a legal
> screen is precisely the class of claim `PUBLIC_CLAIMS_MODE=strict` exists to stop shipping.
> **This screen ships with the scrubber, or its copy states the intent without the number.**
> That is a decision to take before the screen is built, not after.
>
> **Closure never deletes `auth.users`, and the database already refuses to let it.**
> `account_auth_user_fk` is `ON DELETE RESTRICT` — deliberately, and
> `20260902020243_auth_bridge.sql` sets out the reasoning at length: a cascade could not
> reach past `account` anyway (`platform_user`, `session`, `mfa_device` and `auth_event` all
> reference `account(id)` with no cascade of their own), and cascading those too would
> destroy `audit_event` rows retained 7–10 years, which §18.5 explicitly excludes from
> erasure. Physical deletion is not a supported operation. Closure sets `account.archived_at`,
> `locked_at` and `locked_reason`, archives the client, and signs the user out globally;
> erasure is the §18.5 anonymization flow, not a delete.
>
> **One consequence to resolve:** `account_email_active` is `UNIQUE (email) WHERE archived_at
> IS NULL`, so archiving frees the address for re-registration — a second account can be
> created on it while the first is still inside its scrub window. Either hold the address or
> make the scrubber safe against it.
>
> **The optional reason field has nowhere of its own to go.** The only candidate column is
> `account.locked_reason`, which `20260905171542_client_column_grant.sql` deliberately
> withholds from clients as "free text from agent or system" — writing a traveler's parting
> words into an agent-facing field mixes two voices in one column, and the agent later reads
> it as though the system wrote it. Either give closure its own column, or treat the reason
> as a message to Gyasi rather than stored state. Keep the field either way: someone leaving
> is the most useful feedback the business gets. Drop the prototype's "helps Gyasi follow up
> if you reconsider" — §2.5 of the Design System says the brand is not used to sell, and a
> retention hook on a closure screen is exactly that.
>
> The screen is drawn full-screen rather than as a bottom sheet on mobile: a sheet's grabber
> means "swipe this away", which is the wrong affordance for an irreversible action with a
> text field the keyboard covers.

#### 2.5.11 Help & Support
**Purpose:** Access help articles, FAQs, and contact the agent or platform support.
**Primary elements:** Search; FAQ list; "Message Gyasi" CTA; legal links.
**Key actions:** Search; open article; message agent.
**Entry points:** Account Overview; nav footer.
**Related screens:** Conversation Thread.

> **Amended 2026-09-10: the FAQ set is scoped to what a reader can act on.** The artboards'
> list included "How does payment authorization work?" and "Can I revoke a card?" — both
> answer questions about §2.4, which nobody can reach. An FAQ that explains an unreachable
> screen is worse than no FAQ, so those two are held until §2.4 ships and replaced with
> questions that are true today. "Do I pay you a planning fee?" stays and is the most
> important one on the screen: BRD §10.5 prohibits client-facing fees entirely, and this is
> where a traveler asks.
>
> **"Message Gyasi" is the §2.6.3 route, not a mailto,** once that screen exists — and it
> carries the settled "Usually replies the same day" wording, never the public surface's
> unverified "< 2h". The FAQ articles themselves have no CMS: `web/content/public/faq/`
> holds the public ones as typed modules, and this screen should read from there rather than
> introduce a second store.
>
> **"Email platform support" is removed: there is no platform-support desk.** No `support@`
> address exists anywhere in the repo. The app configures exactly one outbound address —
> `env.inquiryEmail`, documented as the "Message Gyasi without an account" destination and
> deliberately null when unset so that nothing invents one — plus a single hardcoded
> `hello@story-tail.com` in `states.tsx`'s `ErrorState`. Story-Tail Adventures is one advisor;
> a second support tier that routes somewhere other than Gyasi does not exist, and offering it
> promises a queue nobody staffs. If the split is genuinely wanted, it needs a real mailbox
> first. Until then this screen has one contact route and it is §2.6.3. **The prototype's
> `support@story-tail.com` button is not to be transcribed.**

---

### 2.6 Messaging

> **Mobile artboards published 2026-09-10; no screen in this section is built yet.** Three
> mobile frames (`design/source-prototype/screens/client-messaging-mobile.jsx`) joined the
> desktop ones in the design project.
>
> **The read side of this section already exists.** `conversation` and `message` have
> policies *and* column grants from `20260907031255_trip_read_policies.sql`, including
> `client_unread_count`, `last_message_preview`, `subject` and `archived_at` — so the inbox
> can be built on grants that are already in place. `message_self_select` also carries the
> internal-note filter, which is what stops the agent's private notes about a client
> appearing in that client's own thread as ordinary messages.
>
> **`trip-message` was written for this section before it existed.** It already creates the
> conversation on first message and denormalizes `last_message_at`, `last_message_preview` and
> `agent_unread_count` — its header says explicitly that the inbox reads those instead of
> joining to the newest message. Two writes are still missing: zeroing
> `client_unread_count` (2.6.1), and the trip-less path (2.6.3).
>
> **§2.6.2 is the same component as §2.2.7**, and both stacks should mount it rather than
> copy it. What §2.2 deliberately left unbuilt stays unbuilt here for the same reasons — no
> typing indicator, no read receipts — and the notification centre that §2.2.2 parked at
> "§2.6" **still has no home**: this section has three screens and none of them is one. That
> gap is recorded rather than resolved.

#### 2.6.1 Messages Inbox
**Purpose:** All conversations the client has with the agent, grouped by trip and including threads that predate any trip.
**Primary elements:** Conversation list (agent initials, subject, last message preview, timestamp, unread indicator); search; filter by trip.
**Key actions:** Open conversation; search.
**Entry points:** Bottom nav "Messages" on mobile; nav rail on web.
**Related screens:** Conversation Thread, New Conversation.

> **Amended 2026-09-10: archive is not a client action.** It was listed as a primary element
> and a key action; neither the desktop artboard nor the mobile one ever drew one.
> `conversation_self_select` filters `archived_at IS NULL`, and widening it so a client could
> read archived threads would silently change what §2.2's `loadDashboard` and `loadTripDetail`
> return — both read `conversation` on the assumption the policy carries that filter. Archive
> is the agent's filing tool for hundreds of threads (§3.10); a traveler with one advisor and
> three threads does not need one. **"Filter by trip" stays** — `conversation.trip_id` is
> granted to `authenticated` and indexed.
>
> **"lead-stage threads" is restated.** The `lead` domain is deferred and unbuilt (§3.8, and
> Data-Model §11), and per BRD §6.5 a quote request creates a Trip in `inquiry`. A thread that
> predates a trip is simply one with `conversation.trip_id IS NULL`, which the schema already
> allows.
>
> **The agent's photo is initials.** `web/lib/images.ts` has no avatar entries at all; every
> `staImg('avatar*')` in the artboards is a stock portrait of a stranger, and putting one on
> Gyasi is worse than initials.
>
> **One write this screen needs that does not exist.** `conversation.client_unread_count` is
> granted and the row renders a badge off it, but nothing zeroes it — so without a
> `conversation-read` write the badge is permanent.

#### 2.6.2 Conversation Thread (Client View)
**Purpose:** Threaded conversation with the agent, for a trip or for no trip yet.
**Primary elements:** Thread header; message bubbles; attachments; compose bar with attachment button; quick-reply chips ("Yes, book it", "I have questions", etc.); link to the related trip, when there is one.
**Key actions:** Send message; attach; tap quick reply; open trip.
**Entry points:** Messages Inbox; Trip Detail; notification.
**Related screens:** Trip Detail.

> **Amended 2026-09-10.** This screen **is** 2.2.7, not a sibling of it — the same component
> mounted from a different list, which is what `web/app/(client)/trips/[tripId]/messages/
> page.tsx` already commits to in its own header. The only structural difference is that
> "open trip" is conditional, because a thread with `trip_id IS NULL` has nowhere to go.
>
> **The typing indicator is removed**, for the reason §2.2.7 already deferred it: there is no
> Realtime presence in this stack. It is worse here — a thread with no trip has no id to
> scope a presence channel to, so even a naive version has no key.
>
> **Read receipts are not shown.** `message.read_by_other_at` is withheld from
> `authenticated` on purpose; telling a traveler when Gyasi read their message is a promise
> about his attention that nobody agreed to make. Reactions are likewise not drawn — there is
> no reaction entity in the model.
>
> **Attachments are listed, not thumbnailed**, for §2.5.4's reason: every signature writes an
> access record, so rendering previews would sign every attachment on every page load.

#### 2.6.3 New Conversation / Start a Message
**Purpose:** Initiate a message before any trip exists.
**Primary elements:** Subject (optional); message body; attach; "Send" CTA; helper text carrying the settled reply-window wording.
**Key actions:** Send; attach.
**Entry points:** Help & Support "Message Gyasi"; Account "Contact agent"; the signed-in error and onboarding-complete escalations.
**Related screens:** Conversation Thread.

> **Amended 2026-09-10: "within X hours" is one settled string, not a variable.** The
> artboards carry five different promises between them, from "reply in < 2h" to "within 48
> hours". §2.1/§2.2 settled the authenticated surface on **"Usually replies the same day"**,
> and the competing "< 2h" lives in `web/content/public/proof.ts` as `avgReplyTime` with
> `verified: false`, fenced by `PUBLIC_CLAIMS_MODE=strict` so it cannot ship unexamined. Use
> the settled string; it is not a per-screen choice.
>
> **This screen must not promise a quote.** Per BRD §6.5 (decided 2026-09-09) structured
> intake goes through `quote-request` and creates a Trip in `inquiry` status. 2.6.3 is prose
> that lands in the inbox. Copy that offers a quote here would open a second intake queue
> bypassing the pipeline that decision consolidated onto.
>
> **It replaces the signed-in mailtos only.** The public `mailto:` path (§2.0.5's "Message
> Gyasi without an account", and `web/lib/public/inquiry.ts`) stays exactly as the phase note
> at 2.0.5 records — that is the no-account path and it is load-bearing. What this screen
> replaces is the signed-in escalations: the dashboard's advisor card, onboarding-complete's
> third action, `states.tsx`'s `ErrorState`, and 2.5.11's "Message Gyasi".
>
> **`trip-message` needs widening rather than a sibling function.** `conversation.trip_id` is
> nullable, so the find-or-create already fits — but note its lookup is
> `.eq("trip_id", tripId)`, and PostgREST renders `.eq("trip_id", null)` as `trip_id=eq.null`,
> which matches nothing. A trip-less thread needs `.is("trip_id", null)` or it creates a fresh
> conversation on every send and the thread fragments one message at a time. `agent_id` is
> read from the client row, never the request, for the reason `quote-request` records.
>
> **Attach has nothing to attach on this screen, and ships disabled here.** `trip-message`
> filters `attachmentDocumentIds` to documents the caller owns, so attaching requires a
> `document` row to exist first — and the only door that creates one requires a trip
> (§2.5.4's blocker). A screen defined by there being no trip yet therefore cannot produce an
> attachment. It turns on with the account-scoped upload endpoint, not before. Attaching an
> *existing* account-level document once that door exists is the natural first use.

---

### 2.7 Mobile-Specific Screens

These are screens that exist only on the mobile app or that are meaningfully different on mobile.

**Phase note on offline:** The SqlDelight-based offline cache architecture is built in Phase 1 (see Data Model Section 21.5) so that mobile work is responsive and resilient to brief network drops. The dedicated **offline UI** — the explicit Offline Itinerary View (2.7.1), the "Last synced" timestamps, and the offline indicators — ships in Phase 3 per BRD Section 13.3.

#### 2.7.1 Offline Itinerary View
**Phase:** Phase 3 (the cache architecture is MVP; the dedicated offline screen and indicators are Phase 3).
**Purpose:** Show the cached itinerary when no connectivity.
**Primary elements:** Itinerary content as in section 2.2.4 with an offline indicator; "Last synced" timestamp; instructions for content that may be unavailable offline (maps, fresh weather).
**Key actions:** View itinerary; tap to call from cached numbers.
**Entry points:** Itinerary Viewer when offline.
**Related screens:** Itinerary Viewer.

#### 2.7.2 Quick Call Advisor
**Purpose:** One-tap call to the advisor from anywhere in the app.
**Primary elements:** Big call button; advisor name and photo; hours of availability; alternate "Send a message" CTA; emergency-contact alternate for after-hours.
**Key actions:** Call; message; view emergency contacts.
**Entry points:** Floating "Help" button; Trip Detail on mobile.
**Related screens:** Conversation Thread, Emergency Contacts.

#### 2.7.3 Emergency Contacts (Mobile)
**Purpose:** Travel-safety contacts visible offline.
**Primary elements:** Advisor; hotel front desk (per trip); supplier emergency line; local police / consulate numbers; insurance hotline.
**Key actions:** Tap to call.
**Entry points:** Trip Detail "Emergency contacts"; Quick Call.
**Related screens:** Quick Call.

#### 2.7.4 Push Notification Permission Prompt
**Purpose:** Native OS prompt with a precursor "soft ask" explaining value.
**Primary elements:** Soft-ask screen (value prop and benefits); "Yes, enable" CTA leading to native OS prompt; "Maybe later".
**Key actions:** Trigger native prompt; defer.
**Entry points:** Post-onboarding; after first trip booked.
**Related screens:** Notification Preferences.

#### 2.7.5 Biometric Login Setup
**Purpose:** Enable Face ID / Touch ID / fingerprint login.
**Primary elements:** Explanation of benefit; "Enable" CTA; success state.
**Key actions:** Enable biometric.
**Entry points:** Post-onboarding; Security Settings on mobile.
**Related screens:** Security Settings.

#### 2.7.6 Calendar Sync
**Purpose:** Sync trip events to the native calendar.
**Primary elements:** Toggle; explanation; per-trip override.
**Key actions:** Enable/disable sync.
**Entry points:** Notification Preferences; Trip Detail "Add to calendar".
**Related screens:** Notification Preferences.

#### 2.7.7 In-App Settings (Mobile)
**Purpose:** Mobile-specific app preferences.
**Primary elements:** Biometric toggle; push toggle; data-saver mode; "Clear cache" action; about/version.
**Key actions:** Toggle preferences; clear cache.
**Entry points:** Profile menu on mobile.
**Related screens:** Notification Preferences, Security Settings.

#### 2.7.8 App Update Required
**Purpose:** Block usage when the app falls below the minimum supported version.
**Primary elements:** Branded message; "Update now" CTA linking to store; minimal copy.
**Key actions:** Tap to update.
**Entry points:** App launch on outdated version.
**Related screens:** None (blocking).

---

### 2.8 Group Trip Coordination (Phase 3)

**Phase:** Phase 3 per BRD Section 13.3. Scoped now so initial information architecture can accommodate them, but the screens below do not ship at MVP.

**Important disambiguation:** A trip with `trip_type = 'group'` (e.g., "Smith Family Reunion") is a single-trip designation managed entirely by the agent and is available at MVP. The screens in this section describe something different — the **multi-client coordination feature** where multiple traveler accounts share an itinerary, exchange messages in a group chat, and invite co-travelers without accounts. The trip-type and the coordination feature are independent concepts.

#### 2.8.1 Group Trip Overview
**Purpose:** Show a group trip's shared context to all participants.
**Primary elements:** Shared itinerary; participant roster; group messages tab; payment-share status (if applicable).
**Key actions:** Open shared itinerary; open group chat.
**Related screens:** Group Chat, Itinerary Viewer.

#### 2.8.2 Co-Traveler Invitation
**Purpose:** Invite co-travelers to view a trip.
**Primary elements:** Invite form; permission level (view itinerary only vs. full); send via email; copy link.
**Key actions:** Send invite.
**Related screens:** Group Trip Overview.

#### 2.8.3 Group Chat
**Purpose:** Group conversation for trip coordination.
**Primary elements:** Threaded group conversation; participant indicators; agent may or may not be in-thread.
**Key actions:** Send; tag; share location.
**Related screens:** Group Trip Overview.

#### 2.8.4 Co-Traveler View (Limited)
**Purpose:** Read-only view for invited co-travelers without full client accounts.
**Primary elements:** Itinerary (read-only); emergency contacts; agent contact CTA.
**Key actions:** View; contact agent.
**Related screens:** Itinerary Viewer.

---

## 3. Agent Screens

### 3.1 Authentication & Activation

Covers both day-to-day authentication and the first-run experience when a new advisor is provisioned into the platform. At MVP this matters only for Gyasi, but designing the flow now means adding additional advisors in Phase 3+ is a configuration change rather than a redesign.

#### 3.1.1 Agent Login Screen
**Purpose:** Authenticate an advisor.
**Primary elements:** Email; password; "Sign in" CTA; "Forgot password?"; MFA-required messaging.
**Key actions:** Sign in.
**Entry points:** Logged-out web visit; mobile app launch (agent mode).
**Related screens:** Agent MFA Challenge.

#### 3.1.2 Agent MFA Challenge
**Purpose:** Validate MFA — required for agents.
**Primary elements:** Code entry; "Use backup code" link.
**Key actions:** Verify.
**Entry points:** Post-credential authentication.
**Related screens:** Agent Dashboard.

#### 3.1.3 Agent Password Reset
**Purpose:** Reset password flow for agents — same as client flow but routed to agent space.
**Primary elements:** Email; reset link; new password.
**Key actions:** Reset.
**Entry points:** Agent Login "Forgot password?".
**Related screens:** Agent Login.

#### 3.1.4 Agent Invitation / Activation Link
**Purpose:** The landing screen when a newly invited agent clicks the activation link in their invitation email.
**Primary elements:** Branded welcome; agent name (from invite); explanation of what activating their account will do; "Begin activation" CTA; "This isn't me" link to flag misdirected invites.
**Key actions:** Begin activation; flag.
**Entry points:** Invitation email link (token-bound, single-use, expiring).
**Related screens:** Account Activation - Set Password.

#### 3.1.5 Account Activation — Set Password
**Purpose:** Initial password setup for a newly activating agent.
**Primary elements:** Email (read-only, from invite); new password; confirm password; strength meter; terms-of-service / agent-policy acceptance; "Activate account" CTA.
**Key actions:** Set password; accept terms.
**Entry points:** Agent Invitation / Activation Link.
**Related screens:** Mandatory MFA Setup.

#### 3.1.6 Mandatory MFA Setup (Agents)
**Purpose:** Force MFA enrollment before the agent can access any client data — non-skippable for agent role.
**Primary elements:** Explanation that MFA is required for agents (not optional); method choice (authenticator app strongly recommended; SMS allowed but flagged); QR code or phone number; verification code field; backup codes display with explicit "I have saved these" confirmation.
**Key actions:** Choose method; enroll; verify; save backup codes.
**Entry points:** Account Activation flow; Agent Profile if MFA is later disabled (it should not be).
**Related screens:** Agent Profile Setup.

#### 3.1.7 Agent Profile Setup
**Purpose:** Capture the agent's profile data that will appear in client communications.
**Primary elements:** Profile photo upload (with crop); display name; preferred pronouns (optional); phone number (with verification step); short bio for client-facing use; social links (Instagram, Facebook, LinkedIn — optional); "Save & continue" CTA; "Skip for now" link (some fields can be deferred).
**Key actions:** Upload photo; fill profile; save.
**Entry points:** Mandatory MFA Setup completion.
**Related screens:** Availability & Calendar Setup.

#### 3.1.8 Availability & Calendar Setup
**Purpose:** Set working hours, time zone, and optional calendar sync so clients see realistic response expectations.
**Primary elements:** Time zone picker (auto-detected, editable); weekly availability grid (per day, with quick-set buttons for "Standard business hours" and "Evenings & weekends"); response-time expectation toggle ("Within X hours during availability"); calendar sync toggles (Google, Apple) with OAuth handoff; "Save & continue" CTA.
**Key actions:** Set hours; sync calendar; save.
**Entry points:** Agent Profile Setup completion.
**Related screens:** Email Signature Setup.

#### 3.1.9 Email Signature Setup
**Purpose:** Configure the signature appended to every outbound email so client comms launch with the right branding from day one.
**Primary elements:** Rich text editor pre-loaded with the default Story-Tail Adventures signature template (Gyasi, Travel Advisor | Story-Tail Adventures | Hosted by Inteletravel | adventures.story-tail.com); editable fields with merge tags; live preview showing how it renders on desktop and mobile email clients; "Save" CTA.
**Key actions:** Customize signature; preview; save.
**Entry points:** Availability & Calendar Setup completion.
**Related screens:** Welcome Tour / First-Run.

#### 3.1.10 Welcome Tour / First-Run Walkthrough
**Purpose:** Orient the agent to the workspace so they know where to look on day one.
**Primary elements:** Step-by-step coachmark tour over the live dashboard (5–7 steps: Worklist, Clients, Trips, Pipeline, Commissions, Messages, Templates); "Skip tour" option; "Restart tour anytime from Help" message; final "You're all set" confirmation with a list of common first-day tasks (e.g., "Import your existing Travefy clients", "Set up your first trip template").
**Key actions:** Step through tour; skip; jump to a first-day task.
**Entry points:** Email Signature Setup completion.
**Related screens:** Agent Dashboard, Client List (Import), Trip Template Library.

---

### 3.2 Dashboard & Pipeline

#### 3.2.1 Agent Dashboard / Worklist
**Purpose:** Action-oriented home for the advisor.
**Primary elements:** Greeting; KPI strip (commission this month, active trips, new leads, unread messages); section: Trips awaiting client response (proposals out); section: Payments due soon; section: New leads to contact; section: Travelers departing in 30 days; section: Recent messages.
**Key actions:** Tap into any item; quick-add (new trip, new client, new lead).
**Entry points:** Post-login; nav "Home".
**Related screens:** Every other agent screen as a destination.

> **Amended 2026-09-19, with the backend built.** Three things in the description above are
> superseded, and the reasons are worth keeping because each one came from the data rather
> than from a preference.
>
> **The KPI strip is the prototype's five, not the four named above.** Gyasi chose them over
> this list on 2026-09-19: pipeline value, booked this month, commission expected with a
> confidence percentage, inquiry-to-book cycle time, and active clients. The same call §2.2
> decision 4 made for navigation — where the prototype and the inventory disagree on a
> surface he uses every day, the drawing wins and the doc is amended. Two of the five had
> nothing behind them, which is why Data-Model §7.4 (PipelineWeight) and §8.8
> (TripStatusHistory) exist.
>
> **"New leads" is not a lead.** The `lead` domain is specified and deliberately unbuilt
> (Data-Model §11); a quote request creates a trip in `inquiry` status (BRD §6.5, amended
> 2026-09-09). The KPI and the worklist section both resolve to inquiry-status trips, and the
> field is `new_inquiry_count` — no column, function or route on the agent side may be named
> `lead`, or the deferred domain comes back by autocomplete. Copy may still say either.
>
> **Amended 2026-10-21: leads are real now, and they are not inquiries (BRD §6.5).** A lead is
> somebody without an account who sent a message (Data-Model §11); an inquiry is still a trip a
> client asked for. The naming rule above now cuts the other way: `new_inquiry_count` and the
> "New inquiries" section stay about trips, and everything about leads is named `lead`. Two
> changes to this screen, web and Android:
> - **"New inquiries" rows show how long each has waited** ("Waiting 2 days", "Arrived today",
>   from `trip.status_changed_at`, the moment it became an inquiry, counted in calendar days in
>   the advisor's time zone), **oldest first**. For a quote request that is when it arrived;
>   the board read carries no `created_at`, and a trip moved back to Inquiry starts waiting
>   again, which is the honest answer. No red SLA flag: the
>   promise is "Usually replies the same day", and an alarm colour does not fit §2's pace. The
>   section still lists every `inquiry` trip, including ones the advisor started; no field
>   records who started it.
> - **A "New leads" section under "New inquiries"** on the web, oldest first, each row the
>   lead's name, how long it has waited and the start of their message, linking to 3.8.2. Only
>   `new` leads; an "Already a client" message is not one. It counts toward "Needs you". The
>   section's old "There is no Leads inbox" line under New inquiries is removed. **Android**
>   shows a "New leads" count with a line pointing to the web, because there is no phone Leads
>   screen.
>
> **Cycle time starts empty and the screen must say so.** `trip.status_changed_at` keeps only
> the latest transition, so the figure is computed from `trip_status_history`, which
> accumulates forward from 2026-09-19. It returns NULL with a zero sample until trips move
> through stages, and a zero-day average would be a claim where an absence is the truth. The
> seed carries synthetic history so the tile can be verified locally.
>
> **Money is scoped to one currency, never summed across them.** Every money figure in the
> strip is the agent's most-used currency alone, with `currency_count` beside it so a screen
> showing one number can name what it left out.
>
> **Amended 2026-09-28 — the rule above is WITHDRAWN, and the case it guarded made
> impossible.** Gyasi: *"I only deal in US Currency I can't operate out of North America.
> All prices I give will be in USD."* §7's "Currency display" open question is answered by
> that, so migration `20260930100000` adds `CHECK (currency = 'USD')` to `trip` and the
> accessors stopped scoping. `dominant_currency` and `currency_count` are replaced by a
> single `currency`, and the note this paragraph describes is gone from the strip.
>
> The order is the point: the constraint lands FIRST and the reporting comes out behind it.
> Deleting the scoping alone would leave one non-USD trip producing a mixed sum with nothing
> on the screen to say so. The accessor still returns NULL rather than a currency name when
> its rows hold more than one, so lifting the constraint degrades the label to unknown
> rather than to wrong.
>
> **Amended 2026-09-23, with the phone frames drawn.**
> `design/source-prototype/screens/agent-dashboard-mobile.jsx` records fourteen numbered
> entries, and the doc carried only some of them. Twelve are the phone frames departing
> from the desktop artboards. Already settled: two above (the inquiry rename and the
> confidence figure), two under §3.2.2 (the enum stages and the advisor filter chips), one
> under §3.2.3 (the availability layer), and one in §4.4 as the Pattern D mapping. Five of
> the six below are the rest that belong to this screen; the calendar grid is recorded
> under §3.2.3, and the thirteenth entry in that file is a seed-and-prototype error rather
> than a departure. The sixth, the top bar, runs the other way — the build departing from
> the phone frames — and is the fourteenth entry there. They are written down because a
> reasoned call that lives only in a prototype comment gets re-derived or assumed away by
> the next reader.
>
> **Quick-add has two items, not the three the Key actions line above names.** "New trip"
> (§3.4.3) and "New client" (§3.3.9) are unbuilt and render disabled with their reasons, per
> the treatment §2.5 settled. The third is cut outright rather than drawn disabled, and the
> distinction is the decision: a disabled control promises a thing that will exist, and
> there is no lead to add. The Key actions line is superseded.
>
> **No month-over-month deltas on any KPI.** The desktop frame carries one per tile ("+18%
> LM", "−3 d vs LM", "+4 this month"). Nothing stores a prior-period snapshot, and last
> month's pipeline value cannot be reconstructed from current rows at all, because
> `trip.total_value_cents` is the value now. Computing the rest live is a second aggregate
> that §3.11 Reporting owns. Cut rather than drawn disabled: a number-shaped hole reads as a
> broken number.
>
> **Client initials, not portraits.** The desktop frames pull stock photographs of strangers
> against named clients. Every other surface in this product answered that the same way (the
> About page, AdvisorCard, ClientTopBar and the wallet all use initials), and these are the
> agency's own clients rather than its advisor.
>
> **No risk dots on "Payments due soon".** The desktop draws high / medium / low in three
> colours. `payment_milestone.status` is `scheduled | paid | waived | overdue`: four states,
> and no risk model anywhere in the schema. Three colours over a four-value enum is a
> control that lies. Days-until goes negative when a milestone is late, which is the real
> signal, and that is what the row shows.
>
> **Every "See all" renders disabled with a reason.** §3.3, §3.4 and §3.10 are unbuilt, and so
> is trip detail, so in this slice the worklist is a read-only screen with no live
> destination. That is a strange first delivery and the frames say so, rather than wiring
> rows to nothing.
>
> > **Overtaken 2026-09-25 on the web, and still true on Compose.** §3.4.2 shipped, so every
> > worklist row carrying a `tripId` — proposals, payments, inquiries, departures — is now a
> > link to `/agent/trips/[tripId]`, and the three sections whose footer was the trip-detail
> > deferral lost it: a deferral naming a section that has since been built is worse than no
> > sentence. "Recent messages" keeps its own, because §3.10 is still unbuilt. The paragraph
> > above still describes `WorklistScreen.kt` exactly — §3.4.2 is web-only, so a Compose row
> > genuinely still has nowhere to go, which is why the two stacks now hold different copy
> > here and `check_copy_parity.py` no longer pairs that string.
> >
> > > **Overtaken on Compose too, 2026-09-30.** §3.4.2 shipped on the phone, so the three
> > > trip sections push `AppRoute.AgentTripDetail` and `AgentCopy.TRIP_DETAIL_DEFERRED` is
> > > deleted rather than re-worded. Both stacks are level again. Two sections keep a
> > > footer and the reason differs: "New inquiries" keeps `LEADS_DEFERRED`, which explains
> > > that a quote request creates a trip rather than a lead (BRD §6.5), and "Recent
> > > messages" keeps `MESSAGES_DEFERRED` because §3.10 is genuinely unbuilt. **"Payments to
> > > settle" lost its footer and gained no tap:** its rows name a `payment_milestone`, not
> > > a trip, and §3.4.15's editor is web-only — so the trip behind one is reached from the
> > > sections above and below it.
>
> **The mobile shell gains a top bar, which neither the frames nor §6.6 draw.** §6.6
> describes the agent mobile shell as a bottom tab bar and nothing else, and the phone
> frames honour that — `MFrame` insets 54px for the status bar and goes straight into
> content, with no header anywhere in the file. The Compose build puts a 56dp bar above the
> content: the screen's name on the left, a "Sign out" text button on the right, a divider
> beneath, structurally identical to the client shell's account bar so the two shells do not
> drift. This is the one entry here where the build departs from the phone frames rather
> than the frames from the desktop.
>
> **The reason is that Worklist is the entire agent shell in this slice.** `nav.resetTo`
> clears the back stack, the other three tabs are unbuilt and draw dimmed and unpressable,
> and on iOS the back handler is a deliberate no-op with no system exit — so there is no
> second screen to hang sign-out on and no gesture that reaches one. It is not a missing
> nicety either: before §3.2, an agent signing in on a phone landed in the *client* shell,
> whose Account tab carries a sign-out. Shipping the agent shell without a bar would have
> removed the only sign-out an agent had rather than merely not added one. A word rather
> than a glyph, because there is no logout mark in the icon set and an unlabelled icon is
> the opposite of findable. No brand lockup, unlike the web top bar, because the mark has an
> 80dp height floor and §6.6's whole argument for this surface is on-the-go density.
>
> **§3.12 (More) takes the sign-out over when it lands**, and the bar keeps the title. Until
> then the frames should gain the bar rather than the build losing it: §6.6's sentence is
> about how *deep* the agent's mobile navigation goes, and a title-and-sign-out bar adds no
> destinations to it.

#### 3.2.2 Pipeline / Funnel View
**Purpose:** Visual representation of all trips by stage.
**Primary elements:** Columns for Inquiry, Proposal Sent, Booked, In Progress, Completed; drag-and-drop or status-change menu; cards per trip with quick info.
**Key actions:** Move stage; open trip.
**Entry points:** Nav "Pipeline".
**Related screens:** Trip Detail.

> **Amended 2026-09-19.** The five columns above are correct and the prototype is not.
> `design/source-prototype/screens/agent-dashboard.jsx` draws `Inquiry · Qualified · Proposal ·
> Booked · Traveling`; `qualified` and `traveling` do not exist in the `trip_status` enum,
> which is `inquiry · proposal · booked · in_progress · completed · cancelled`. Recorded as a
> prototype defect rather than chased with a migration — the Data Model and this document
> agree against the drawing, and the document hierarchy puts both above it.
>
> `cancelled` is the sixth value and a real destination, but not a funnel column: it is
> filtered off the board and surfaced as a count beneath it, so cancelled trips are excluded
> without becoming invisible.
>
> **The stage change is built and is the first writer of `trip` anywhere.**
> `agent-trip-status` requires the `expectedVersion` the board was rendered from and answers
> **409** when it no longer matches — `trip.version` has existed since the initial migration
> and nothing had ever honoured it. Dropping a card back into its own column is a 200 with
> `changed: false` and writes no history row.
>
> **The "All advisors / Gyasi" filter chips in the prototype are not built.** There is one
> advisor until P3, and a filter with a single option is noise rather than an honest disabled
> state.
>
> **Amended 2026-09-23, with the web board built. Three deliberate substitutions against
> §4.4's Pattern B variant mapping, recorded here because the hierarchy says an intentional
> change amends the document rather than a code comment. §4.4's tablet half shipped as
> written; these are the phone picker, the web column sizing, and the move gesture.**
>
> **On a phone the stage-picker is a row of `?stage=` links, not a swipe.** §4.4 specifies
> "one stage at a time, swipe between stages". The board ships one DOM at every width —
> `.agent-board-column` is `display: none` below `md` unless it is the selected stage — and
> the picker above it is five `<Link>` pills carrying the stage and its count. One stage at
> a time is honoured; the gesture is not. Three reasons, in the order they decided it. A
> link keeps the stage in the URL, so a stage is shareable and the back button means what
> it says, where a swipe leaves no address. The board stays a server component, because
> only the per-card stage menu needs to be a client island; a swipe would make the whole
> board one. And the count rides on each pill, so the agent can see where the work is
> before switching, which a swipe cannot show. Reversing this is a client wrapper around
> the same markup and the same `?stage=` value, so the substitution costs nothing later.
>
> **The five-up web kanban is flexible columns, not five fixed ones.** §4.4 says web shows
> all five side-by-side, and the drawing's columns are 272px. Five of those need 1400px of
> board and the agent container caps at 1336, so fixed columns put the fifth stage behind a
> horizontal scrollbar on the very viewport that is supposed to show the whole funnel. From
> §4.2's web breakpoint the columns go `flex: 1 1 0` and the scroller is switched off.
> Between `md` and there — §4.4's tablet — they stay 272px in a horizontal scroller, which
> is the "2-3 stages at once with horizontal scroll" that mapping asks for.
>
> **Drag-and-drop is not built, and that is a choice rather than a deferral.** §4.4 names it
> for web and the artboard subtitles the screen "Drag a card to change its stage." The stage
> change ships as the menu on each card — the other half of what the Primary elements line
> above already allows ("drag-and-drop **or** status-change menu"), and the half that works
> on all three viewports with one code path and one `expectedVersion` check. The two reasons
> that settle it rather than merely favour it: WCAG 2.2 SC 2.5.7 requires a single-pointer
> alternative for every drag and BRD §11 commits to AA, so the menu has to exist either way;
> and a drop has no confirmation, while moving a trip to `booked` is what §3.7's commission
> entry hangs off — a mis-drop between neighbouring columns is silent where a menu names the
> destination in words. The artboard should be corrected.

#### 3.2.3 Calendar View
**Purpose:** Calendar of trips and key dates.
**Primary elements:** Month/week/agenda toggle; trip departures and returns; payment due dates; agent availability blocks.
**Key actions:** Tap event; create event.
**Entry points:** Nav "Calendar".
**Related screens:** Trip Detail.

> **Amended 2026-09-19.** The availability layer is deferred.
> `agent_availability.time_off_blocks` is `jsonb` with no declared schema, so there is nothing
> to validate a parse against — the same gap Data-Model §7.4 cites as its reason for making
> PipelineWeight a table rather than a jsonb column. `agent_availability_self()` returns the
> row and the calendar renders the layer absent with a stated reason; defining the shape is
> §3.12's job, and it is one of the two items the build is waiting on.
>
> Departures, returns and payment due dates are all served and are built. Month is the web
> default, agenda the mobile one, per §4.4.
>
> **Amended 2026-09-23, with the phone frames drawn. The desktop artboard's month grid is
> not real arithmetic.** `design/source-prototype/screens/agent-dashboard.jsx` builds the
> month as a fixed 35 cells with a hardcoded three-day leading offset and allows exactly one
> event per date. Real months need the offset for the month in question, 28 to 31 days, six
> rows when a long month starts late in the week, and several events on one date: a departure
> and a payment falling together is routine rather than an edge case. The web build computes
> it properly in its own date-injected module (`web/lib/agent/calendar.ts`) instead of
> following the drawing, and mobile is agenda-first per §4.4, which sidesteps the grid
> entirely. Recorded as a prototype defect: the desktop frame should be corrected.
>
> **`?view=` pins a view at every width; unset is the responsive default.** §4.4 asks for a
> different default per viewport — agenda on mobile, week on tablet, month on web — and the
> first version of this screen read `?view=` and nothing else, so a phone loaded the
> seven-column month table at roughly 49px a day cell. Both branches now sit in the DOM and
> an `md` breakpoint (in the page's `sx` since the MUI migration; first in `web/styles/agent.css`) chooses between them, which gets the two defaults
> §4.4 asks for with no client state, no viewport sniffing and no layout shift. When
> `?view=` is set it wins at every width, so a month link opens as a month on a phone and
> both views stay shareable. The distinction worth recording is that unset is now a
> *responsive* default rather than a literal "month" — a reader who assumes the parameter
> always has an effective value will misread the agenda a phone renders.
>
> **Week is deferred, so tablet gets the month grid.** §4.4's tablet half is a week view.
> Every event §3.2.3 serves is all-day — departures, returns and payment due dates — so a
> week view today would be a time grid with nothing in the time axis, which is a worse month
> grid rather than a different one. It becomes meaningful when §3.12 lands availability with
> hours, which is the same dependency the availability layer above is waiting on. Stated as
> a deferral rather than left as a gap.

---

### 3.3 Client Management (CRM)

#### 3.3.1 Client List / Roster
**Purpose:** Searchable list of all clients owned by the agent.
**Primary elements:** Search; filters (status, tags, last contacted, lifetime value); list rows (name, email, last trip, next trip, lifetime value); bulk-select; "Add client" CTA.
**Key actions:** Search; filter; open client; bulk-tag; bulk-message.
**Entry points:** Nav "Clients".
**Related screens:** Client Detail, Create Client.

> **Amended 2026-09-26, on shipping this screen.** 3.3.1 is built, on the web and on the
> phone. The rest of §3.3 follows in two more changes — 3.3.2 through 3.3.8 (detail and its
> six tabs), then 3.3.9, 3.3.10 and 3.3.12 (the write path). **3.3.11 Merge Clients is
> deferred to §3.9**, where it already exists as 3.9.7 ("Same as 3.3.11"); it is the
> riskiest write in the section and belongs next to the account-admin tools it shares a
> screen with. The roster's row menu names it with its reason rather than dropping it.
> **Built 2026-10-16 with §3.9's PR 2**: see the merge note under §3.9.7.
>
> **`client.lifetime_value_cents` is not what the money column reads, and the reason is a
> defect in this document.** Data-Model §6.1 calls the column "Computed; cached for
> sort/filter" and its own `COMMENT` repeats it. Nothing computes it. There is no trigger,
> no function and no Edge Function in the repository that writes it; the only write anywhere
> is one hand-set seed row, and that row was stale by $6,920. Reading the cache would have
> put a confident `$0` against every real client — a figure that is wrong rather than
> missing, which is the worse of the two. `agent_client_roster()` derives lifetime value
> from committed trips (`booked`, `in_progress`, `completed`), and the cache is left alone
> rather than quietly back-filled: maintaining it is a write-path concern and belongs with
> the §3.3.9/§3.3.10 change or a trigger, not with a read.
>
> **Money is scoped to one currency PER CLIENT, not per agent.** §3.2 settled that a money
> figure names one currency and says how many it left out. The scope here is the row,
> because two clients on one roster can legitimately bank in different currencies and an
> agent-wide dominant currency would mislabel every row that did not share it. The currency
> is chosen over the very trips the figure sums, so the label is true of that figure rather
> than merely near it, and a client with nothing committed gets a dash rather than a
> labelled zero.
>
> **Amended 2026-09-28 — the per-client scoping is WITHDRAWN with §3.2.1's, but the last
> clause above is NOT.** Story-Tail is USD only (see §3.2.1's amendment of the same date),
> so `lifetime_currency_count` and the asterisk it drove are gone from both the roster and
> the Overview tab. **A client with nothing committed still gets a dash rather than a
> labelled zero**, and that is a separate rule with a separate cause: the accessor returns
> a NULL `lifetime_currency` for a client with no committed trip, and a labelled $0.00 would
> claim they have spent nothing where the truth is that nothing has been booked yet. It
> survives the removal deliberately, and `rls_agent_clients.sql` asserts it on both the
> roster and the detail so it cannot be lost as collateral.
>
> **The filter chips are read from the book, and the two the prototype draws disagree with
> each other.** The page frame draws `Active · VIP · Honeymoon · Family · Lead · Archived`;
> the rail inside the detail shell draws `Active · VIP · Honeymoon · New`. Both disagree with
> the schema — `client.tags` is free-form with no vocabulary table and no CHECK — so a
> hardcoded row would offer filters matching nothing and omit every tag Gyasi actually types.
> The built screen has a status pair (Active/Archived) plus tag chips derived from the
> agent's own clients, with counts, from `agent_client_roster_summary().tag_facets`. The
> "filters (status, tags, last contacted, lifetime value)" line above is therefore partly
> superseded: status and tags are built; last-contacted and lifetime-value are sort
> dimensions rather than filters and are not built.
>
> **Bulk-select is cut, not drawn disabled.** The prototype draws a checkbox in the header
> and in every row and nothing consumes them. Bulk-tag is a write that arrives with §3.3.9;
> bulk-message needs §3.10, which is unbuilt. §6.4's own amendment settled the principle when
> it cut the top bar's search field rather than disabling it — a control that does nothing is
> worse than no control. The column arrives with the action behind it. "New client" runs the
> other way and renders disabled with its reason, because §3.3.9 is a real planned screen.
>
> **Two phone departures from §4.4's Pattern B, both because of §6.6.** Pattern B mobile says
> "filter and search collapsed behind icon buttons"; the phone roster keeps SEARCH VISIBLE
> and collapses only the filters. §6.6 scopes the agent's phone to "on-the-go tasks rather
> than deep work", and for a roster the on-the-go task *is* the search — putting the one
> control that serves it behind a tap to save 56pt inverts the section's purpose. And the
> phone APPENDS where the web build pages: Previous/Next is Pattern B's desk half, and paging
> a book of business back and forth on a phone is deep work by another name.
>
> **The phone shows one trip line where the table shows two columns.** A row has room for
> one, and the useful half for an advisor looking someone up on the move is the trip that has
> not happened yet — so it shows the next trip, falls back to the last, and shows nothing only
> when there is neither. A client travelling right now reads "Now · Saint Lucia" instead of a
> date.
>
> Mobile artboards for this screen were drawn and pushed back to the design project
> (`screens/agent-crm-mobile.jsx`, frame 3.3m.1); the remaining eleven arrive with the changes
> that build them.

> **Amended 2026-09-26, on shipping the bulk action.** Bulk-select was cut from the first
> pass of this screen because nothing consumed it. **Bulk-tag is built now, and the checkbox
> column comes with it** — on the table only. The phone's card list does not get checkboxes:
> a card row is one link covering the whole card, a checkbox inside an anchor is neither
> valid nor operable, and tagging twenty-five clients at once is not one of the on-the-go
> tasks §6.6 scopes that surface to.
>
> **Bulk-message is still not here**, and this screen's "Key actions" line should be read as
> naming two actions of which one exists. It needs §3.10, which is unbuilt.
>
> **One tag, one direction, one call.** The action adds or removes a single tag. A list of
> tags, or a mixed add-and-remove, makes partial success unreportable — "3 of 6 changed" says
> nothing when six clients were each offered four different edits.
>
> **The count reported is what MOVED, not what was selected.** A client that already carried
> the tag, one already at the 20-tag cap, and one belonging to another advisor are all
> deliberately indistinguishable in the answer, because telling them apart would confirm that
> an id exists. The receipt says "Added to 4 clients. The other 2 were already tagged."
>
> **Tagging bumps `client.version` without checking it.** The write is set-valued and
> idempotent, so there is nothing for a stale expectation to protect. The bump is still
> required in the other direction: the edit form (3.3.10) overwrites the whole tags array, so
> without it an edit form opened before a bulk tag would silently undo it on save.

#### 3.3.2 Client Detail / Profile
**Purpose:** Single-pane view of a client.
**Primary elements:** Header card (photo, name, contact, lifetime value, tags); tabs: Overview, Trips, Messages, Documents, Notes, Activity Log; quick actions (new trip, send message, log call).
**Key actions:** Navigate tabs; quick actions.
**Entry points:** Client List; Lead conversion.
**Related screens:** All client sub-screens, Trip Detail, Conversation Thread.

> **Amended 2026-10-21 (BRD §6.5).** A client who first reached out as a lead shows "First
> reached out as a lead on [date]" under the header, linking to that lead (3.8.2). The earliest
> linked lead wins. Web only, like §3.8.

#### 3.3.3 Client Overview Tab
**Purpose:** Snapshot of the client's profile and preferences.
**Primary elements:** Contact info; addresses; important dates (birthday, anniversary); travel preferences; household / companions; loyalty programs.
**Key actions:** Edit any section.
**Entry points:** Client Detail.
**Related screens:** Edit Client.

#### 3.3.4 Client Trips Tab
**Purpose:** All trips for this client, current and past.
**Primary elements:** Tabs (active, past); trip cards.
**Key actions:** Open trip; create new trip for this client.
**Entry points:** Client Detail.
**Related screens:** Trip Detail, Create New Trip.

#### 3.3.5 Client Messages Tab
**Purpose:** All conversations with this client.
**Primary elements:** Thread list with previews.
**Key actions:** Open thread; start new thread.
**Entry points:** Client Detail.
**Related screens:** Agent Conversation Thread.

#### 3.3.6 Client Documents Tab
**Purpose:** All documents associated with the client (across trips).
**Primary elements:** Document list; filters by type and trip.
**Key actions:** View, download, share.
**Entry points:** Client Detail.
**Related screens:** Document Upload.

#### 3.3.7 Client Notes Tab
**Purpose:** Internal notes only the agent sees.
**Primary elements:** Note list with timestamps; rich text editor for new note.
**Key actions:** Add, edit, delete.
**Entry points:** Client Detail.
**Related screens:** None.

#### 3.3.8 Client Activity Log
**Purpose:** Audit-style timeline of significant events for this client.
**Primary elements:** Timeline (logins, payment authorizations, status changes, agent actions); filter. *(Amended 2026-10-16: "payment authorizations" are gone with §2.4; pay link changes and paid marks (§3.6.6) take their place in the trail.)*
**Key actions:** Filter; tap event for detail.
**Entry points:** Client Detail.
**Related screens:** Audit Event Detail.

> **Amended 2026-09-26, on shipping 3.3.2 – 3.3.8.** The detail surface is built, on the web
> in full and on the phone as a read. Seven SECURITY DEFINER accessors back it — the Overview
> needs two, one row of the client's own facts and a list of household companions, and
> `travel_preference` rides the Overview row because its `client_id` is UNIQUE.
>
> **The tab strip is SIX, and the prototype's seventh is disabled rather than cut.**
> `CRMShell` draws "Account admin" with no artboard behind it; those screens are §3.9. A
> disabled control promises a thing that will exist and §3.9 is a real planned section, which
> is the distinction §3.2.1 settled — the roster's bulk-select was cut instead, because
> nothing will ever consume it there.
>
> **3.3.3 has no distinct drawing and now has no distinct screen.** `A333_OverviewTab` is
> literally `return <A332_ClientDetail/>`. The Overview IS the detail's default tab, which is
> what the prototype was saying; it is recorded here so the next reader does not go looking
> for a seventh screen.
>
> **The Snapshot's "Anniversary · Sep 14 (surprise flag)" is an invented field.**
> `client.important_dates` is `{label, date, recurring}` (Data-Model §6.1) and there is no
> surprise flag anywhere in the schema. The date survives, the flag is dropped — the same
> class as §3.4.2's "Booking source" and §3.2.2's "Qualified" column. **"Frequent flyer ·
> AAdvantage Platinum" is real but lives elsewhere**: `travel_preference.loyalty_programs`,
> so it moved to the Preferences card where its data is. The loyalty NUMBER is never
> rendered on either surface — it is an account credential, and a booking needs the
> programme and the tier.
>
> **The Preferences card shows the dietary NOTE, not just the chips.** The closed vocabulary
> from `20260904124903` has no slug for an allergy, so a real one arrives in
> `travel_preference.dietary_notes` — the migration's own comment calls it "the allergy the
> chip list cannot say". "Pescatarian" without "shellfish is a hard no" is worse than useless
> to whoever books the restaurant.
>
> **3.3.8 is `audit_event`, and sign-ins are NOT in it.** The description above names logins
> first and the prototype draws one. Sign-ins live in `auth_event` and already have their own
> screen — **3.9.6 Login Activity** — so putting them here would build half of §3.9.6 under a
> different heading and give two screens separate reads of one table. The tab unions events
> targeting the CLIENT with events targeting their TRIPS, and that union is load-bearing: a
> card authorization is recorded against the trip it was raised for, so scoping to the client
> alone would have left the tab whose whole purpose is the timeline showing almost nothing.
> A line at the foot of the tab says where sign-ins are rather than leaving a reader to wonder.
>
> **Three columns are unnameable rather than merely unselected**, asserted at apply time and
> again in the test file: `document.storage_key`/`checksum_sha256` (a signed URL is
> `trip-document-url`'s job), `companion.passport_number_encrypted` (the expiry and country
> are what a trip needs; the number is not, and an accessor that returns it makes every caller
> a place it can leak from), and `audit_event.ip_address`/`user_agent` (forensic columns that
> belong to §3.9.6).
>
> **3.3.7's delete is an archive**, per Data-Model §20.1's soft-delete set, and only the
> AUTHOR may edit or archive — enforced in SQL, not just offered in the UI. There is no
> optimistic locking: `client_note` has no `version` column, Data-Model §20.4 lists the tables
> that do, and adding one is a Data-Model change rather than this change's business.
>
> **The prototype's 300px client rail inside the detail is not built.** `CRMShell` redraws the
> roster down the left of every tab. That is a second paginated read on every tab for a list
> the previous page already showed, and §4.4's Pattern C asks for "persistent left
> navigation" — which the agent rail already is.
>
> **Two phone departures.** The tab strip SCROLLS, which is Pattern C mobile's own
> instruction and the opposite of the roster's wrapping chips. And the phone fetches ALL SEVEN
> reads at once and switches tabs locally, where the web page fetches one tab's per
> navigation: a tab on a desk is a navigation worth making shareable, and a tab on a phone is
> a thumb moving two centimetres. The phone's Notes tab LISTS notes and does not compose them,
> per §6.6.

#### 3.3.9 Create Client
**Purpose:** Add a new client record.
**Primary elements:** Required (name, email); optional (phone, address, DOB, important dates, preferences, tags); "Invite to portal" toggle.
**Key actions:** Save; save and create trip.
**Entry points:** Client List "Add"; Lead conversion.
**Related screens:** Client Detail.

#### 3.3.10 Edit Client
**Purpose:** Modify an existing client.
**Primary elements:** Same as Create Client.
**Key actions:** Save; cancel.
**Entry points:** Client Detail edit actions.
**Related screens:** Client Detail.

> **Amended 2026-09-26, on shipping 3.3.9, 3.3.10 and 3.3.12.** All three are built, on the
> web only — §6.6 scopes the agent's phone to "on-the-go tasks rather than deep work", and a
> form is the definition of deep work. Four departures from the prototype, each deliberate:
>
> **The address is six fields, not one.** The artboard draws a single "Address" line.
> `address` is a real table with `line1`, `line2`, `city`, `region`, `postal_code` and
> `country` (Data-Model §6.2), and one free-text box cannot be split back into them later
> without guessing. When all six are blank the link is cleared rather than a row of nulls
> being stored.
>
> **Important dates are a repeater, not a text field.** `client.important_dates` is jsonb
> shaped `{label, date, recurring}`. A text box would have stored prose that no birthday
> reminder can read. The prototype's "surprise flag" is dropped for the reason 3.3.2 records:
> it has never existed in the schema.
>
> **"Invite to portal" renders disabled.** The invite flow is §3.9.3, unbuilt. A toggle that
> silently does nothing on save is worse than one that says why it is off.
>
> **"Save & create trip" renders disabled**, for the same reason against §3.4.3.
>
> **Restore is not drawn anywhere in the prototype** — only the Archived filter chip implies
> it exists. It is built as the archive dialog's mirror, minus the reason field: an archive
> is a decision worth explaining and a restore is an undo.
>
> **Archive and restore are ONE function, not two.** `client.status` sits outside the column
> grant to `authenticated` and `client.archived_at` sits inside it, so a row where only one
> moved reads as archived through the roster accessor and active through the detail header.
> One write moves both or neither.
>
> The archive **reason** has no column on `client` and is not invented one; it rides the
> `audit_event` metadata, which is where "why was this record archived" belongs anyway. It is
> the one field value these functions put in the trail — an update audits the NAMES of the
> fields that moved and none of their values.
>
> **Optimistic locking is real here.** Both the edit and the archive take the `client.version`
> they were shown and refuse a stale write (Data-Model §20.4). A duplicate email is answered
> with the existing client's id rather than a refusal, so the form can offer a link to the
> record the advisor already has.

#### 3.3.11 Merge Clients
**Purpose:** Combine two client records.
**Primary elements:** Source and target picker; field-by-field merge picker (which value wins); preview of merged record; "Merge" CTA with confirmation.
**Key actions:** Pick winning values; merge.
**Entry points:** Client List; Client Detail "More actions"; Login Support tools.
**Related screens:** Client Detail.

#### 3.3.12 Archive / Restore Client
**Purpose:** Hide a client without deleting.
**Primary elements:** Archive confirmation with reason field; restore from "Archived" filter.
**Key actions:** Archive; restore.
**Entry points:** Client Detail "More actions".
**Related screens:** Client List.

---

### 3.4 Trip Builder & Management

**Phase note on API search tabs:** Screens 3.4.5 through 3.4.8 each describe a "Search" tab (Amadeus, Hotelbeds, Widgety, Viator) and a "Manual" tab. Per BRD Section 13.1, the **Manual** tab is the Phase 1 (MVP) path — agents enter components by hand. The **Search** tab integrations are Phase 2 per BRD Section 13.2. At MVP, the screens still exist with the Search tab visible but disabled or labeled "Coming in Phase 2"; this avoids reshaping the trip-builder UI when search is added.

#### 3.4.1 Trip List
**Purpose:** All trips owned by the agent.
**Primary elements:** Search; filters (status, client, supplier, destination, dates); columns (client, destination, dates, status, total, commission, last activity); bulk actions.
**Key actions:** Search; filter; open trip; create new trip.
**Entry points:** Nav "Trips".
**Related screens:** Trip Detail.

> **Amended 2026-09-27, on shipping this screen.** Built on the web; there is no phone
> treatment and none is owed yet, because Trips is not one of §6.6's four agent tabs and
> §3.4 has no phone artboards at all.
>
> **Six stage chips, where the prototype draws four.** `A341_TripList` offers All, Inquiry,
> Proposal, Booked and Traveling; `trip_status` has six values. On the seed that is 13
> completed trips out of 26 — half the book with no chip to reach it from the screen called
> "Trips". Completed and Cancelled both ship. They are **checkboxes**, not §3.3.1's radios:
> a client is active or archived and never both, but "show me proposals and booked" is an
> ordinary ask and the accessor already took an array. The default is the four live ones, so
> the screen still opens on work in progress rather than on a decade of history.
>
> **Archived is an exclusion, not a chip.** §3.4.16 archives a trip to take it off the
> working surfaces, so a filter that could show them again would undo the point. Cancelled
> is the opposite and *is* askable: a cancelled trip is still a record of work, and its
> commission reversal is something an advisor looks up.
>
> **"Bulk actions" on the Primary elements line is now one action: bulk stage change**
> (chosen 2026-09-27). Bulk cancel is deliberately not among them — §3.4.16 is a whole
> screen with an impact list and a mandatory reason, and neither survives a checkbox column.
> The write is guarded per trip by the stage the screen was showing, because setting a stage
> overwrites where §3.3.1's bulk tag could not; a trip somebody else moved meanwhile is
> skipped rather than clobbered, and the advisor is told so.
>
> **Two controls the prototype draws are absent rather than disabled.** Its "Filter" button
> opens a sheet the chips already make unnecessary at this width, and its "Sort · Departure"
> chip offers a sort with one option — the list is already in departure order, nulls last,
> because a trip with no dates is an inquiry nobody has planned. "New trip" *is* drawn
> disabled, because §3.4.3 is a real planned screen.
>
> **The Entry points line is now true.** It said "Nav 'Trips'", and until this screen existed
> that entry pointed at a route that 404'd while trip *detail* was reachable only from the
> worklist, the pipeline and the calendar.

#### 3.4.2 Trip Detail (Agent View)
**Purpose:** All the operational detail an agent needs for a trip.
**Primary elements:** Header (client, dates, status, total, commission); tabs: Overview, Components, Itinerary, Payments, Documents, Messages, Notes, Activity; status-change menu; quick actions (message client, request card, send proposal).
**Key actions:** Edit; change status; navigate tabs.
**Entry points:** Trip List, Client Trips Tab, Pipeline, Calendar, Lead Conversion.
**Related screens:** All trip sub-screens.

> **Amended 2026-09-25, on shipping this screen.** All eight tabs are built, on the web only.
> The eight lines above are otherwise correct and stay; what follows is where the build
> departs from the drawing, where it departs from the two lines above that have since gone
> stale, and what an advisor can and cannot do here in this slice. Written down because a
> reasoned call that lives only in a commit message gets re-derived by the next reader.
>
> **Components and Itinerary are two tabs, exactly as the Primary elements line says, and
> the prototype is not.** `design/source-prototype/screens/agent-trip.jsx`'s `A342_TripDetail`
> folds the component rows into a single "Itinerary" section with a count chip. They are
> genuinely different reads — a flat `trip_component` list against the
> `itinerary_day`/`itinerary_activity` narrative, which an activity links back through
> `itinerary_activity.component_id` — so the merge would have cost a tab rather than saved
> one. The document hierarchy puts this section above the drawing; recorded as a prototype
> defect rather than reshaped.
>
> **No "Booking source" field in the at-a-glance grid.** The prototype draws one ("Inteletravel
> · Sandals") and no such column exists on `trip`, or anywhere else in the schema. Same class
> as §3.2.2's `Qualified` and `Traveling` columns: an invented field, recorded rather than
> chased with a migration. The grid ships the six the data supports — trip type, destination,
> travelers, dates, card on file and last activity — plus the cancellation reason and refund
> status, which appear only on a trip that has them.
>
> **Three of the four header actions render disabled with their reasons**, per the treatment
> §2.5 settled and §3.2.1 repeats: Duplicate (§3.4.4), Client preview (§3.3.2) and Send
> proposal (§3.5). The Primary elements line's "quick actions" are superseded — "message
> client" waits on §3.10 and "request card" on §3.6, so neither is drawn at all rather than
> drawn disabled, because the row they would sit in already carries three promises.
>
> **The status-change menu is §3.2.2's `StageMenu`, reused verbatim** rather than a bespoke
> "Mark booked" button. It already offers every stage a trip can move to, which is a superset
> of what one fixed-target button would do, and it is the same audited write — a second
> control onto one endpoint is a second thing to keep honest.
>
> **The Entry points line is superseded in both directions.** Trip List (§3.4.1) is unbuilt,
> and "Lead Conversion" cannot happen at all: the lead domain is deferred and a quote request
> creates a trip in `inquiry` directly (BRD §6.5, amended 2026-09-09). What actually reaches
> this screen today is the worklist's rows, the pipeline's cards and the calendar's events —
> the three §3.2 surfaces, whose trip references were read-only until this screen existed and
> are now links.
>
> **The Notes tab writes; the other seven read.** `trip.notes` had no write path anywhere in
> the codebase before this, and it is the only thing an advisor can edit here — "Edit" on the
> Key actions line means the note and the stage, not the trip's fields. Editing components,
> dates and travelers is §3.4.4's, which is why that screen and not this one is the
> trip builder.
>
> **Messages is read-only, and shows the internal notes.** Composing is §3.10. The traveler's
> own policy hides `message.is_internal_note` from them; this screen deliberately shows it,
> because the advisor wrote it.
>
> **Web only at MVP, and this one is a gap rather than a decision.** `agent-trip.jsx` carries
> no phone frame for any §3.4 screen — unlike §2.2, which has a `-mobile.jsx` twin — so there
> was nothing to build Compose against. §4.4 maps this screen to Pattern C and does not mark
> it web-primary the way it does 3.4.4, 3.4.13 and 3.4.14, so a phone treatment is still owed
> and wants artboards first, per the artboards-first rule.
>
> > **Closed 2026-09-30.** The artboards came first:
> > `design/source-prototype/screens/agent-trip-mobile.jsx` draws this screen at two of its
> > eight tabs (Overview and Itinerary — one frame cannot show a strip moving) with twelve
> > numbered departures, and the Compose screen shipped against them. **This is the only
> > §3.4 screen with a phone surface**, and the other fifteen are named in that file's
> > departure 1 with the reason each is absent, so the 1:1 parity convention is tracked
> > rather than abandoned.
> >
> > **All eight tabs, read-only** (Gyasi, asked at approval 2026-09-29). That reads like a
> > contradiction of §6.6's "intentionally narrower than web" and is not: §3.3.2 already
> > settled what narrower means on this surface, keeping every real tab and dropping only
> > the one that was disabled on the web too. Narrower is about **writes and navigational
> > depth**, not about how much an advisor may look at — someone standing at a gate needs to
> > read anything about a trip; what they will not do on a phone is build one.
> >
> > **No write controls at all, not even disabled ones.** The web header's stage menu, "Save
> > as template", "Cancel trip" and builder link are all absent, replaced by one sentence
> > saying where they are. That is the opposite of the treatment three paragraphs above
> > ("render disabled with their reasons") and the difference is room: a desk header has
> > space for four controls and their tooltips, and a 375pt screen spends four taps finding
> > out none of them work.
> >
> > **The Notes tab reads here where it writes on the web.** The write path exists —
> > `agent_set_trip_notes` shipped with the desk screen — so this is a scope line rather
> > than a missing capability, and the easiest one to move if Gyasi wants notes on the phone.
> >
> > **The phone reads an eighth accessor the desk screen's Overview tab does not.**
> > `agent_trip_itinerary_meta` is fetched for one column, `published_at`, so the Itinerary
> > tab can lead with **Published** or **Draft**. A draft day-by-day looks exactly like a
> > published one, and without that line an advisor can tell a client "it is in your app"
> > about a trip the client cannot open.
> >
> > **Three things the phone derives that the desk screen does not, all recorded here
> > because they are decisions rather than translations:** the status chip folds in the next
> > unpaid milestone (so a booked trip with a balance eleven days out reads "Final payment
> > due", which is the thing to act on); the header carries the dates and traveler count so
> > the at-a-glance grid drops those two rows; and the Payments tab leads with a summary
> > line — nothing scheduled, everything settled, or what is next — which is where "Next
> > payment" went after being drawn in the glance first. The next-due milestone is selected
> > on `status IN ('scheduled','overdue')`, the same set `agent_trip_overview` uses for
> > `next_unpaid_due_date`, so the summary line and the chip above it cannot contradict
> > each other.

> **Amended 2026-10-16 — no card on this screen (§3.6 reshaped).** The "request card" quick
> action in the Primary elements line is gone for good, not waiting on §3.6: there is no card
> to request. The at-a-glance grid's **"card on file"** row is removed on the web and the
> phone, since no card is ever on file. The Payments tab becomes §3.6.1 Trip Payments on the
> web (milestones with their pay links, Mark paid, Send link). On the phone it stays
> read-only and may show each milestone's link site name and status; no write moves there.

#### 3.4.3 Create New Trip — Type Selector
**Purpose:** Choose what kind of trip to build.
**Primary elements:** Trip-type tiles (Cruise, All-Inclusive Resort, Multi-Destination, Group, Custom); template option ("Start from a template"); client picker; "Next" CTA.
**Key actions:** Pick type; pick template; pick client; continue.
**Entry points:** Dashboard "Create trip"; Client Detail "New trip"; Lead conversion.
**Related screens:** Trip Builder Workspace.

> **Amended 2026-09-27, on shipping this screen.** Built on the web. Five controls across
> §3.2, §3.3 and §3.4.1 were disabled waiting on it and are now live: the trip list's CTA,
> the client detail header's "New trip", the client Trips tab's, the client form's "Save &
> create trip", and the top bar's quick-add — which became the two-entry menu its own note
> promised when it was one unbuilt action away from being a menu.
>
> **Five trip-type tiles, where the prototype draws six.** `A343_NewTripType` adds a
> "Honeymoon" tile and `trip_type` has no such value — a honeymoon is an all-inclusive or a
> custom trip. The third invented field found in §3.4, after the dining component sheet
> (§3.4.10 in the drawing) and §3.4.2's "Booking source". The all-inclusive tile's hint says
> where honeymoons live rather than pretending the tile was never drawn.
>
> **A trip is born in `inquiry` and the Key actions line's "continue" does not offer a
> stage.** Every other status is a *transition*, and a transition owes a
> `trip_status_history` row naming what it moved from; a trip created straight into `booked`
> would be a booking with no record of having been proposed. The screen says so in a line,
> because an advisor who expected otherwise would go looking for the stage control.
>
> **"Start from a template" renders disabled.** The Primary elements line names it and
> `trip_template` has no rows — §3.4.13 is the screen that fills it. A picker that opens on
> an empty list is worse than a control that says why it is off.
>
> **The client picker is a `<datalist>`, not search-as-you-type.** An advisor's book is tens,
> not thousands, so a round trip per keystroke would filter a list the browser filters
> itself — and it keeps the control a plain `<input>`, so the form works with JavaScript off.
> `agent_client_roster` already takes `p_search` for the day that changes.
>
> **The Entry points line's "Lead conversion" cannot happen** and is superseded, for the
> reason §3.4.2's amendment already gives: the lead domain is deferred and a quote request
> creates a trip in `inquiry` directly (BRD §6.5, amended 2026-09-09). What reaches this
> screen is the five controls above, three of them carrying `?client=` so the advisor is not
> asked again for somebody the previous screen already knew.

#### 3.4.4 Trip Builder Workspace
**Purpose:** Main canvas for assembling a trip.
**Primary elements:** Trip header (title, dates, travelers — editable inline); component list; "Add component" CTA; price total; commission projection; save state indicator.
**Key actions:** Add component; reorder; edit; save draft; preview proposal.
**Entry points:** Create New Trip flow; Trip Detail "Edit components".
**Related screens:** Add Trip Component, Edit Trip Component, Itinerary Editor, Proposal Builder.

> **Amended 2026-09-27, as the screen was built — and §3.4.5 – §3.4.12 were built with it,
> as one sheet.** The nine screens from here to §3.4.12 shipped together; the notes below
> cover all of them.
>
> **The canvas is a flat ordered list, not the prototype's day grouping.**
> `A344_TripBuilder` draws "Day 1 · Arrival", "Day 2 · Beach" with an "Add to Day N" under
> each. Those days are `itinerary_day` rows and that screen is **§3.4.14**, the Itinerary
> Editor — a separate table, a separate entry here, and a separate write. This screen's own
> Primary elements line says "component list", and the thing being reordered is
> `trip_component.order_index`, which has no day in it. Grouping by date would also fight
> the reorder: the groups would order by date while the rows inside them ordered by index,
> and moving a row between groups would be two different writes wearing one gesture.
>
> **Reorder is a pair of arrow buttons, not the drawn drag handle.** A drag is pointer-only,
> so an accessible build needs these buttons alongside it anyway — and they work with
> JavaScript off, on a screen an advisor uses all day. The drag can be added on top later;
> it would post the same list to the same write.
>
> **Eight "add" buttons in the drawing, seven kinds in the schema.** The rail lists "Dining ·
> manual" and `A3410_AddDining` draws a sheet for it; `component_kind` has no `dining` value
> and Data-Model §23 (settled 2026-09-27) ruled that a dinner reservation is a `custom`
> component. The fourth invented field found in §3.4, after §3.4.3's "Honeymoon" tile and
> §3.4.2's "Booking source". "Something else" is where it lands.
>
> **The rail's supplier names are dropped.** The prototype labels read "Flight · Amadeus",
> "Hotel · Hotelbeds", "Cruise · Widgety", "Tour · Viator". All four are **Phase 2**
> integrations, none is wired, and a label naming a search the button does not do is the
> same defect as a deferral pointing at a section that will not deliver it. The sheet says
> what is actually coming, once, instead of four buttons each implying it.
>
> **§3.4.5, §3.4.6 and §3.4.8's "Search | Manual" tab pair is not drawn at all.** A disabled
> control is honest when the thing behind it is a planned screen — that is the call §3.4.2's
> "Account admin" tab got. Half a sheet rendered dead is not the same thing. One line names
> Phase 2 instead.
>
> **§3.4.5 – §3.4.12 are one form, parametrised by kind.** §3.4.12's own entry says "Same
> form as the corresponding Add screen, pre-filled", and the seven kinds differ only in
> which fields they show and what those fields are called. The design prototype reached the
> same conclusion from the other side: its `CompModal` is a single parametrised component
> and the eight screens are calls to it. The sheet is a URL (`?add=<kind>` / `?edit=<id>`),
> not a modal — the back button closes it, a link can point at it, and the canvas stays
> visible while the advisor types.
>
> **A field label is the advisor's word, not the column's.** `location` is "Route" on a
> flight and "Pickup" on a transfer; `confirmation_number` is "Booking reference", "Booking
> number" and "Policy number". Nobody calls a policy number a confirmation number out loud.
>
> **A supplier picker was added, and it is not in the drawing.** `trip_component.supplier_id`
> has existed since the initial migration with nothing ever writing it —
> `trip.total_value_cents`'s exact shape, found the same week. Picking a supplier also fills
> in their `default_commission_pct`, which is what stops `commission_cents` sitting at zero
> on every row and §3.7 reading a book with no commission in it.
>
> **"Save draft" and "Preview proposal" from the Key actions line are not buttons.** There is
> no draft state to save — every write lands immediately and the totals recompute, so a save
> button would do nothing — and previewing a proposal is §3.5.6, which is unbuilt. Neither
> renders rather than rendering dead.

#### 3.4.5 Add Trip Component — Flight
**Purpose:** Add a flight via Amadeus search or manual entry.
**Primary elements:** Tab: Search (Amadeus integration) | Manual; search form (origin, destination, dates, pax, cabin); result list; manual form (airline, flight number, dates, times, confirmation, cost, commission rate); "Add to trip" CTA.
**Key actions:** Search or enter manually; pick result; save.
**Entry points:** Trip Builder "Add component".
**Related screens:** Trip Builder.

#### 3.4.6 Add Trip Component — Hotel/Resort
**Purpose:** Add a hotel/resort via Hotelbeds search or manual entry.
**Primary elements:** Tab: Search | Manual; search form; result list with property cards; rate/room picker; manual form (supplier, hotel name, address, dates, board, room type, confirmation, cost, commission rate).
**Key actions:** Search or enter manually; pick; save.
**Entry points:** Trip Builder.
**Related screens:** Trip Builder.

#### 3.4.7 Add Trip Component — Cruise
**Purpose:** Add a cruise (Widgety display + manual booking detail at MVP).
**Primary elements:** Cruise picker (line, ship, date); Widgety-sourced itinerary preview; manual fields (booking reference, cabin, dining time, gratuities included Y/N, cost, commission).
**Key actions:** Pick cruise; enter booking; save.
**Entry points:** Trip Builder.
**Related screens:** Trip Builder.

#### 3.4.8 Add Trip Component — Excursion / Tour
**Purpose:** Add an activity from Viator or manual entry.
**Primary elements:** Tab: Search | Manual; search form; activity cards; manual fields.
**Key actions:** Pick or enter; save.
**Entry points:** Trip Builder.
**Related screens:** Trip Builder.

#### 3.4.9 Add Trip Component — Transfer
**Purpose:** Add an airport transfer or ground transport (manual at MVP).
**Primary elements:** Manual form (supplier, type, pickup, drop-off, date/time, cost).
**Key actions:** Save.
**Entry points:** Trip Builder.
**Related screens:** Trip Builder.

#### 3.4.10 Add Trip Component — Insurance
**Purpose:** Add a travel insurance referral or policy reference.
**Primary elements:** Provider picker; policy reference; coverage summary; "Add" CTA.
**Key actions:** Save.
**Entry points:** Trip Builder.
**Related screens:** Trip Builder.

#### 3.4.11 Add Trip Component — Other / Custom
**Purpose:** Catch-all for anything the structured types don't cover.
**Primary elements:** Free-form name; date; time; cost; notes.
**Key actions:** Save.
**Entry points:** Trip Builder.
**Related screens:** Trip Builder.

#### 3.4.12 Edit Trip Component
**Purpose:** Modify an existing component.
**Primary elements:** Same form as the corresponding "Add" screen, pre-filled.
**Key actions:** Save; remove from trip.
**Entry points:** Trip Builder component tap.
**Related screens:** Trip Builder.

#### 3.4.13 Trip Template Library
**Purpose:** Manage reusable trip templates (e.g., "Sandals 7-Night Honeymoon", "Disney Cruise — Family of 4").
**Primary elements:** Template list with previews; create from existing trip; edit; delete.
**Key actions:** Create, edit, apply, delete.
**Entry points:** Trip Builder "Save as template"; Create New Trip "From template"; nav "Templates".
**Related screens:** Trip Builder.

> **Built 2026-09-28, and it gave two shipped columns their first producer.**
> `trip_template` had eight columns, RLS, a slot in the agent-domain lockdown list and ZERO
> rows; `trip.template_id` referenced it and had never been set. **Three deferrals came due
> here and all three are honoured rather than deleted:** `duplicateTripDeferred` (repointed
> at this section during §3.4.4 precisely because duplicating and templating are one
> mechanism), `NEW_TRIP_COPY.templateDeferred` and `BUILDER_COPY.templatesDeferred`.
>
> **What it captures** (Gyasi, asked at approval): the bookings plus the day-by-day. The
> payment schedule was the third option and was declined.
>
> **DATES BECOME OFFSETS**, which is the whole engineering problem. Every date in the
> payload is an integer offset from the source trip's start, so a pattern saved from a
> December trip produces March dates in March. Times are stored verbatim. Data-Model §8.6
> carries the shape and the allow-list.
>
> **"Delete" in the entry above is a SOFT delete, and the word on screen is "Retire."** A
> hard delete would fail outright on any template a trip has used — `trip.template_id`
> references the table with no `ON DELETE` clause — and trips built from a pattern keep
> their history either way.
>
> **APPLY IS NOT ON THIS SCREEN**, and the prototype's "Use" button is the one thing here
> that is not built. Applying needs a TRIP to apply to and this screen has none; the two
> real doors are §3.4.3's "start from a template", where the trip is about to exist, and
> the builder's rail, where it already does. A button that cannot know its own object is
> the control §6.4's amendment argues against. What the library has instead is rename and
> retire, which are its own verbs.
>
> **Nor is the prototype's card photograph.** `trip_template` has no image column and should
> not: the picture on the prototype's card is of the resort, which belongs to the supplier.
> Dropped rather than invented, the same call §3.3.2 made about the drawn "surprise flag".
>
> **NOT on the nav rail**, despite this entry naming nav "Templates" as a door. §6.4's
> amendment settled the prototype's seven entries as final and `nav.ts` records that
> Templates and Settings stay off deliberately. The roster's header carries the link
> instead.
>
> **Apply is additive and idempotent.** It appends components after whatever is already
> there and creates only the itinerary days whose `day_number` is missing, so a day the
> advisor has written cannot be overwritten — the property §3.4.14's generator has, for the
> same reason. `trip.template_id` is the idempotency key. A trip with no `start_date` gets
> its bookings and **no** day-by-day, because `itinerary_day.date` is NOT NULL: a day-by-day
> is a calendar and a dateless inquiry has none.
>
> **A failed apply on the create path is reported, not swallowed.** `createTripAction` does
> not fail the create when the pattern does not apply — the trip is real and losing it to
> recover from a seeding problem is the worse trade — but the first version of that landed
> in the builder reading "0 pieces / Nothing in it yet", which is character for character
> what choosing "Start from scratch" produces. The outcome now rides in `?seeded=` so the
> builder can tell the two apart.

#### 3.4.14 Itinerary Editor (Agent)
**Purpose:** Translate trip components into a presentable day-by-day itinerary.
**Primary elements:** Day-by-day timeline; drag-to-reorder activities; per-block editor (morning/afternoon/evening) with rich text for descriptions; "Gyasi's Tip" callout editor; auto-generate from components CTA.
**Key actions:** Auto-generate; manually edit; reorder; add tip; save.
**Entry points:** Trip Detail "Itinerary"; Trip Builder.
**Related screens:** Itinerary Preview, Trip Builder.

> **Amended 2026-09-28, as the screen was built.**
>
> **This is where the day grouping lives, and §3.4.4's amendment already said so.** The
> design prototype draws days inside the builder; `itinerary_day` and `itinerary_activity`
> are their own tables and this is their screen. What ties the two is
> `itinerary_activity.component_id`, one-directional — an entry may point at a booking, a
> booking does not know its entry.
>
> **"Auto-generate" is additive and idempotent, and that is the whole design.** The Key
> actions line says "Auto-generate" and says nothing about a second press. An advisor who
> rewrote "AA 1413 · MIA → MBJ" as "Your flight to paradise" has done the thing this screen
> exists for, so a generator that overwrites it has destroyed the feature rather than a row.
> It creates the days the trip's date range needs, adds one entry per component with no
> entry pointing at it, and touches no existing entry ever. Run twice, the second run
> answers `noop`. The button states that promise beside itself rather than in a confirmation
> dialog an advisor would learn to dismiss.
>
> **It does not generate an `insurance` component.** A client's day-by-day does not include
> "your policy is in effect" — that is a fact about the trip, not a thing that happens on a
> morning. Every other kind does, `custom` included. An advisor who wants it there adds the
> entry by hand and the generator then leaves it alone.
>
> **The fixture made the case for itself.** Trip 0040's seeded itinerary covered Dec 4–7 on
> a Dec 4–11 trip, so half the days did not exist and the return flight added in §3.4.4 had
> nowhere to live.
>
> **Reorder is arrow buttons, not the drawn drag handle** — the same call §3.4.4 made, for
> the same reasons: a drag is pointer-only so the keyboard path would be these anyway, and
> they work with JavaScript off on the screen with the most typing.
>
> **`itinerary.version` is not an optimistic lock here.** Gating a per-entry write on a
> whole-itinerary version would make editing day 1 then day 2 a conflict with yourself. What
> the column is for on this table is said by the two beside it, `published_at` and
> `last_published_at`: it is bumped on every change so §3.5's publish can answer "changed
> since the client last saw it".
>
> **"Rich text" from the Primary elements line is plain text.** `itinerary_activity.body` is
> `text` with no markup contract anywhere in the schema, and inventing one here would mean
> §2.2.4's traveler view and §3.5's proposal both had to learn to render it. A textarea, and
> the decision recorded rather than silently downgraded.
>
> **Intro and closing notes are not on this screen.** `itinerary.intro_note` and
> `closing_note` exist, but they are the proposal's covering letter and belong to §3.5, which
> is where the Related screens line points.

#### 3.4.15 Trip Payment Schedule
**Purpose:** Manage deposit and final-payment dates and remind the client.
**Primary elements:** Schedule rows (date, amount, paid Y/N, paid date); reminder cadence toggle.
**Key actions:** Add row; edit; trigger reminder.
**Entry points:** Trip Detail "Payments".
**Related screens:** Card Use Log, Conversation Thread. *(Card Use Log is now Payment History, 3.6.6; see the 2026-10-16 note below.)*

> **Amended 2026-09-29, as the screen was built.**
>
> **`trip.total_paid_cents` had no producer, and this screen is what exposed it.**
> Data-Model §9.5 said PaymentMilestone *"is what finally gives `trip.total_paid_cents` a
> producer"*; five accessors read the column and nothing wrote it. 20 trips claimed
> $81,390 of payments with no schedule behind them, and of the three that had a schedule,
> two contradicted it — one showing a final balance marked `overdue` while the trip claimed
> that exact amount as paid. It is also an input rather than a display figure:
> `wallet/authorize/[tripId]` subtracts it from the trip value to show a traveler the
> balance they are authorizing a card against. Fixed in `20260929100000`.
>
> **The schedule and the money are two writes, and stay apart at every layer.**
> `agent_upsert_payment_milestone` says what the supplier expects and when;
> `agent_set_milestone_paid` says whether the money moved, and only the second can reach
> `total_paid_cents`. The Primary elements line reads "date, amount, paid Y/N, paid date"
> as one row, and building it as one form would have let a label edit move the figure above.
>
> **"Paid Y/N" is a four-value select, not a checkbox.** `payment_milestone_status` has
> `scheduled`, `paid`, `overdue` and `waived`, and a checkbox makes two of them unreachable.
> `waived` is the one that matters: §9.5 says suppliers do forgive milestones, and a waived
> one must not raise what the client has paid.
>
> **The schedule reads in due-date order.** `agent_trip_payments` ordered by `order_index`
> alone, which Data-Model §9.5 calls "display order" with due_date as the tiebreak — and
> that is backwards for dated payments. A deposit added after the final balance sorted below
> it, and the Overview sidebar's "next unpaid" was the next INSERTED rather than the next
> DUE. `order_index` keeps its job as the stable tiebreak.
>
> **"Trigger reminder" and the reminder cadence toggle are not built.** Both wait on §3.10,
> where agent messaging gets built, and nothing in the schema can send on a client's behalf
> yet. The control renders disabled with its reason — the call §3.4.2's "Account admin" tab
> got, since §3.10 is a real planned section.
>
> > **Amended 2026-10-14 (§3.10 Stage 2 grilling, Gyasi).** "Remind the client" goes live.
> > The schedule draws ONE button in its header, not one per row, so it reminds about the
> > **next unpaid milestone in due-date order**, the one the Overview sidebar calls "next":
> > it opens that trip's thread (or starts it) with the template picker open on Payment
> > reminder, and `{{payment.label}}`, `{{payment.amount}}` and `{{payment.dueDate}}` fill
> > from that milestone. `payment.amount` is what is still OWED on it (amount less paid), the
> > number a reminder is about. With nothing left unpaid the button stays off and says so.
> > The money is paid to the supplier, never to Story-Tail (BRD §10.5), and the starter copy
> > says so. **The reminder cadence toggle stays off**: automatic reminders need a scheduler
> > that sends on the advisor's behalf, and they matter most once email exists (Stage 4).
> >
> > > **Amended 2026-10-16 — the reminder carries the pay link.** The Payment reminder
> > > template gains `{{payment.link}}`, filled from the same next unpaid milestone's pay
> > > link (below). When that milestone has no link, the token is flagged missing like any
> > > other (§3.10.3): "Insert as-is" is off and Send refuses while it is left in, so the
> > > advisor adds the link first or takes the token out by hand.
>
> **Removing a payment is a hard delete.** `payment_milestone` is not on Data-Model §20.1's
> soft-delete list, has no `archived_at`, and nothing references it — unlike §3.4.4's
> components, which `itinerary_activity.component_id` points at. The copy says so rather
> than implying it can be undone, and the audit row is the only record left.
>
> **No "amount owing" anywhere in the copy.** BRD §10.5 prohibits client-facing billing, so
> these rows describe what a *supplier* expects, never a bill from us. "Due" is the
> supplier's date and "on file" is money we have a record of.

> **Amended 2026-10-16 — a pay link per milestone (Gyasi, by grilling; web only).** Each
> schedule row gains an optional **pay link** field: the supplier's own payment page, or a
> Travefy invoice link Gyasi makes when the supplier has none. One link per milestone, not
> per booking, since one trip can have two suppliers. The rules:
>
> - **`https://` only.** Anything else is refused on save, on the web and again on the
>   server.
> - **Advisor only.** Only the advisor adds, changes or removes a link. Clients read it on
>   their payment timeline (§2.2.3) and can never write it.
> - **Audited.** Every add, change or removal writes an `audit_event` row with the old and
>   new value, because a swapped link could send a client's money to the wrong place. Those
>   rows are what Payment History (§3.6.6) shows.
> - **Shown as its site name** (for example `royalcaribbean.com`) in the row, with the full
>   address on hover.
> - **A Travefy invoice may only pass along supplier costs**, never a planning, consultation
>   or service fee (BRD §10.5). The app stores the link only; what is on the invoice is
>   Gyasi's to keep right in Travefy.
>
> Marking a row paid stays `agent_set_milestone_paid`, now with an optional confirmation or
> reference number and note (§3.6.5). The 2026-09-29 note above about
> `wallet/authorize/[tripId]` reading `total_paid_cents` is history: that route is retired
> with §2.4. The Related screens line's Card Use Log is now §3.6.6 Payment History.

#### 3.4.16 Cancel / Archive Trip
**Purpose:** Mark a trip as cancelled, with reason and refund tracking.
**Primary elements:** Cancellation reason; refund status; supplier-side action checklist; "Confirm cancellation" CTA.
**Key actions:** Cancel; archive.
**Entry points:** Trip Detail "More actions".
**Related screens:** Trip Detail.

> **Built 2026-09-28.** A §4.4 Pattern J dialog on the trip detail header, on the native
> `<dialog>` element the way §3.3.12's archive dialog is.
>
> **Most of the backend was already here**, built during §3.4.1: `agent_set_trip_status`
> makes a reason mandatory on `cancelled`, is the only writer of `trip.cancellation_reason`
> anywhere, and refuses to cancel in bulk with a comment pointing at this screen.
> `20261001100000` added the refund half — a four-value vocabulary on `refund_status`, and
> a new `refund_detail` column for the specifics a state cannot carry.
>
> **IT IS ALSO THE EDIT DIALOG.** A refund that is `pending` on the day a trip is cancelled
> becomes `full` or `partial` weeks later, so a write-once cancellation would rot exactly
> the way `refund_status` already had. Re-opening it on a cancelled trip is a correction:
> the RPC answers `reason_changed`, writes no history row, and the button reads "Save
> details".
>
> **Two of the prototype's four impact lines are NOT rendered, because they are not true of
> this system.** `agent-trip.jsx:588` draws *"Card authorization will be revoked"* — nothing
> revokes it; there is no revoke path on the agent side at all, §3.6 owns that and is
> unbuilt. The line is inverted into the truth: the authorization **stays**, and that is
> something to go and deal with. *"Sandals cancellation fee · $120 per policy"* is dropped
> outright: no column in the schema stores a supplier cancellation fee, and inventing one
> on a cancellation screen is how an advisor comes to trust a number nobody computed. The
> remaining lines are derived from the trip and verified against behaviour — the dialog says
> commission will drop by $1,318 and the dashboard figure then drops by exactly that.
>
> > **Amended 2026-10-16.** There are no card authorizations any more (§2.4 retired, §3.6
> > reshaped), so the dialog drops the authorization line altogether. Pay links on the
> > trip's milestones stay as they are; cancelling does not change them.
>
> **Not built: the supplier-side action checklist** named above. It needs per-supplier
> cancellation terms, which nothing stores, and §3.7's `payment_terms` has the same gap.
> The dialog says plainly that cancelling tells no supplier rather than drawing an
> unbacked checklist.
>
> **"Archive" in the title is a separate action and is NOT this dialog.** `trip.archived_at`
> already has a producer and the roster already excludes archived trips unconditionally;
> cancelling and archiving are different states, and the seed carries a fixture that is
> archived-but-completed precisely so the two exclusions cannot be confused.
>
> **Amended 2026-10-12 (§3.7 Stage 5): cancelling offers to close the trip's open
> commission.** A cancelled trip's Expected and Invoiced ledger lines used to stay open: the
> ledger kept showing them as owed and statement matching kept offering them. The dialog now
> lists those lines (supplier, status, amount; up to 100) under one checkbox, "Mark these 2
> lines as Lost" ("Mark this line as Lost" for one), **checked by default when cancelling**
> (Gyasi, 2026-10-12). Received, Disputed, Lost and removed lines are never touched. The save
> sends each line at the version listed, and only lines still as listed are closed, in the
> cancel's own transaction with an audit row each. When any lines were named, a receipt stays
> on screen: it leads with "Trip cancelled." (or "Details saved."), then how many were marked
> Lost, how many had changed since the page loaded and were left alone, and any the answer
> did not account for, which it never claims as closed. The checkbox also appears on "Save
> details" for a trip already cancelled, which is how a trip cancelled before this shipped is
> cleaned up, but **unchecked** there: a line still open on a cancelled trip was most often
> reopened on purpose, and fixing a refund note must not lose it again (review, 2026-10-12).
> Moving a trip back out of Cancelled reopens nothing (each line is reopened from 3.7.3), and
> a late payment still lands, because 3.7.6's Resolve offers Lost lines. This is the
> prototype's "Commission expectation removed" made true of the ledger; the forecast line
> above already was.

---

### 3.5 Proposal & Itinerary

#### 3.5.1 Proposal Builder
**Purpose:** Compose the proposal the client will receive.
**Primary elements:** Cover header editor (hero image, title, opening note); component selector (which components to include in the proposal); pricing summary; "Time-sensitive" toggle; closing note editor.
**Key actions:** Edit; preview; send.
**Entry points:** Trip Builder "Preview proposal"; Trip Detail "Send proposal".
**Related screens:** Proposal Preview, Send Proposal.

#### 3.5.2 Proposal Preview
**Purpose:** Show the proposal exactly as the client will see it.
**Primary elements:** Read-only render of the proposal in client styling.
**Key actions:** Return to builder; proceed to send.
**Entry points:** Proposal Builder.
**Related screens:** Send Proposal.

#### 3.5.3 Send Proposal
**Purpose:** Email the proposal to the client.
**Primary elements:** Recipient (client email); CC/BCC; subject (templated, editable); body (templated, editable); "Send" CTA; option to schedule.
**Key actions:** Send; schedule.
**Entry points:** Proposal Preview.
**Related screens:** Proposal Sent Confirmation.

#### 3.5.4 Proposal Sent Confirmation
**Purpose:** Confirm the email left successfully and surface next steps.
**Primary elements:** Success message; "Track engagement" CTA (open/click tracking); "Back to trip" CTA.
**Key actions:** Track; back to trip.
**Entry points:** Send Proposal completion.
**Related screens:** Trip Detail.

#### 3.5.5 Itinerary Auto-Generator
**Purpose:** Translate components into a draft day-by-day itinerary.
**Primary elements:** Day-by-day preview; toggles for what to include (transit times, free-time blocks, Gyasi's tips placeholders); "Generate" CTA.
**Key actions:** Generate; refine; save.
**Entry points:** Itinerary Editor "Auto-generate".
**Related screens:** Itinerary Editor.

#### 3.5.6 Itinerary Preview (Agent)
**Purpose:** Read-only render of the itinerary in client styling for the agent to QA.
**Primary elements:** Mirror of Client Itinerary Viewer.
**Key actions:** Back to editor; publish update.
**Entry points:** Itinerary Editor "Preview".
**Related screens:** Itinerary Editor, Publish Update.

#### 3.5.7 Publish Itinerary Update
**Purpose:** Push an updated itinerary live with optional client notification.
**Primary elements:** Diff summary (what changed); notify client checkbox; custom note to client; "Publish" CTA.
**Key actions:** Publish; cancel.
**Entry points:** Itinerary Editor "Save and publish".
**Related screens:** Trip Detail.

---

### 3.6 Supplier Payments (Agent)

> **Amended 2026-10-16 — §3.6 reshaped: the app never holds a card (Gyasi, by grilling).**
> This section was "Payment & Card Management". It planned a card vault per trip and a
> 3.6.4 Reveal Card Number "via Stripe's API". That screen cannot exist: Stripe never gives
> back a full card number for a stored card, only the brand, last 4 and a fingerprint, and
> there is no reveal. The services that can show a number to a person cost about $127 a
> month (PCI Vault) up to about $1,000 a month (VGS, Basis Theory, Evervault), and Gyasi
> cannot carry that. Stripe Vault and Forward only posts a card to a short list of approved
> supplier APIs and never shows a number to anyone.
>
> **So the ruling is: the app never holds a card.** No vault, no Stripe, no tokens, no
> reveal, in P1 and until a new decision. Stripe leaves the stack. Clients pay each supplier
> themselves, through a **pay link** on each `payment_milestone`: the supplier's own payment
> page, or a Travefy invoice link Gyasi makes when the supplier has none. One optional link
> per milestone. Only the advisor adds, changes or removes a link, it must be `https://`,
> and every change writes an `audit_event` row, because a swapped link could send a client's
> money to the wrong place. Only the advisor marks a milestone paid. A Travefy invoice may
> only pass along supplier costs, never a planning, consultation or service fee (BRD §10.5);
> the app stores the link and nothing about what is on the invoice.
>
> **Screens:** 3.6.1 Trip Payments, 3.6.2 Send Payment Link, 3.6.5 Mark Paid and 3.6.6
> Payment History stay. 3.6.3, 3.6.4 and 3.6.7 are removed. The numbers are kept as they
> were so links from other docs and commits still land in the right place. The client side
> of this (the pay button and "I've paid") is under §2.2.3, and §2.4's card screens are
> retired.
>
> **Web only, no phone treatment, like §3.7.** The phone's Trip Detail Payments tab
> (§3.4.2) stays read-only; it can show a milestone's link site name and status, and every
> write here lives in a browser. The artboards in
> `design/source-prototype/screens/agent-payment.jsx` are redrawn first, and building waits
> for Gyasi's OK on them.

#### 3.6.1 Trip Payments
**Purpose:** One place to see and manage how a trip's suppliers get paid: every milestone, its pay link, and where it stands.
**Primary elements:** Milestone list in due-date order (label, supplier, due date, amount due, amount paid, status chip: scheduled, paid, waived or overdue); per milestone, the pay link shown as its site name (for example `royalcaribbean.com`) with the full address on hover, or "No pay link yet"; per row actions; a short note that clients pay suppliers directly and Story-Tail never charges a fee.
**Key actions:** Add, change or remove a pay link (https only, audited); mark a milestone paid (3.6.5); send a milestone's link to the client (3.6.2); open the payment history (3.6.6).
**Entry points:** Trip Detail "Payments" tab (§3.4.2); the §3.4.15 payment schedule table; the worklist's "Payments to settle" rows (§3.2.1, web), which open the trip.
**Related screens:** Send Payment Link, Mark Paid, Payment History, Trip Payment Schedule (3.4.15).

> 3.6.1 and §3.4.15 read the same `payment_milestone` rows. §3.4.15 is where the schedule
> itself is shaped (label, amount, due date); this screen adds the link and the money side.
> Whether they ship as one tab or two is for the redrawn artboard to settle, not a reason
> to keep two copies of the list in step.

#### 3.6.2 Send Payment Link
**Purpose:** Send the client a milestone's pay link in the trip's message thread, so they can pay the supplier when it suits them.
**Primary elements:** Milestone picker (defaults to the one it was opened from); the Payment reminder template (§3.10.3) merged with that milestone, including `{{payment.link}}`; editable message preview; "Send" CTA.
**Key actions:** Edit the message; send.
**Entry points:** Trip Payments row "Send link"; §3.4.15 "Remind the client".
**Related screens:** Trip Payments, Conversation Thread (Agent View) (3.10.2), Template Picker (3.10.3).

> This is the §3.4.15 "Remind the client" flow pointed at one milestone: it opens the trip's
> thread with the picker on Payment reminder. A milestone with no link leaves
> `{{payment.link}}` flagged as missing, like any other missing field, so it cannot be sent
> by accident. The message in the thread is the record; nothing else is stored.

#### 3.6.3 Authorization Request Sent
**Removed 2026-10-16.** There is no card authorization to request. The payment link message in the trip thread (3.6.2) is its own record, so there is nothing separate to track.

#### 3.6.4 Reveal Card Number (Audited)
**Removed 2026-10-16.** Stripe never returns a full card number for a stored card, and a vault that shows one to a person costs more than the business can carry. The app holds no card at all, so there is nothing to reveal.

#### 3.6.5 Mark Paid
**Purpose:** Record that a supplier milestone has been paid. Only the advisor does this.
**Primary elements:** Milestone summary (label, supplier, amount due); amount paid; date paid; confirmation or reference number (optional); note (optional); "Mark paid" CTA. A waived milestone is set from the status, not here.
**Key actions:** Mark paid; cancel.
**Entry points:** Trip Payments row "Mark paid"; a client's "I've paid" message in the thread (§2.2.3), which the advisor checks with the supplier first.
**Related screens:** Trip Payments, Payment History.

> Writes through `agent_set_milestone_paid`, the same path §3.4.15 already uses, so it is
> the only thing that can move `trip.total_paid_cents`. A client's "I've paid" never
> changes the record; it is a message for the advisor to check.

#### 3.6.6 Payment History
**Purpose:** A read-only record, per trip, of every time a milestone was marked paid and every time a pay link was added, changed or removed.
**Primary elements:** Event list (when, who, milestone, what changed; for a link, the old and new site name); filter by milestone.
**Key actions:** Filter; open the milestone.
**Entry points:** Trip Payments "History"; Trip Detail "Activity" tab.
**Related screens:** Trip Payments, Client Activity Log (3.3.8).

> Read from `audit_event` rows, which every link change and paid mark writes. No new table.

#### 3.6.7 Set or Update Spending Limit
**Removed 2026-10-16.** Spending limits belonged to card authorizations, which are retired with §2.4.

---

### 3.7 Commission Tracking

#### 3.7.1 Commission Dashboard
**Purpose:** At-a-glance commission performance.
**Primary elements:** KPI cards (this month earned, this month received, YTD, pipeline forecast); trend chart; status breakdown (expected / invoiced / received).
**Key actions:** Drill into any metric.
**Entry points:** Nav "Commissions"; Agent Dashboard.
**Related screens:** Commission List.

> **Amended 2026-10-11, on shipping this screen (§3.7 Stage 1).** Built on the web. No phone
> treatment: Commission is not one of §6.6's four agent tabs and the design has no phone
> artboards for §3.7 (`mobileScreens={null}`).
>
> **The four tiles are the prototype's, not the list above** (Gyasi, 2026-10-11).
> `A371_CommissionDashboard` draws YTD received, Expected · 90d, At risk and Avg rate; the
> line above names this month earned, this month received, YTD and pipeline forecast. The
> prototype won, and the two tiles that could be read two ways were settled before any code:
>
> - **YTD received** is money that ARRIVED this calendar year in the agent's time zone,
>   compared with the same window a year earlier (Jan 1 to today's date last year, not the
>   whole of last year). Ledger grain.
> - **Expected · 90d** is TRIP grain, from `trip.total_commission_cents`: booked trips
>   starting in the next 90 days plus every trip in progress. Not ledger lines — most booked
>   trips have no line yet, because they have not been invoiced.
> - **At risk** is the UNPAID GAP on disputed lines, `expected − fee − received`, never below
>   zero. Not their full expected amount: money that already arrived is not at risk.
> - **Avg rate** is expected over gross, weighted by gross, across the same lines YTD sums.
>
> So this screen reads both numbers Data-Model §10.1 keeps apart — the trip-grain forecast
> and the line-grain ledger — and the tile labels say which is which. **Only At risk is a
> link** (to the ledger filtered to Disputed), because it is the one drill that lands on
> exactly the lines it sums. "Status breakdown" is not a separate element: the ledger's five
> chip counts are it.
>
> **Import CSV and Export render disabled with their reason.** Import is §3.7.5. Export waits
> for §3.7.3: a ledger download carries every client's name, Data-Model §18.3 audits any bulk
> export of client data, and the audit record needs the Edge Function the first commission
> write brings. **Added, not drawn:** a Dashboard / Ledger view strip, the shape §3.2 uses for
> several views under one rail destination; §3.7.6 and §3.7.7 join it when they ship.

#### 3.7.2 Commission List
**Purpose:** All commission entries.
**Primary elements:** Filters (supplier, status, trip, date range); columns (trip, client, supplier, gross, rate, expected, status); export.
**Key actions:** Filter; export; tap entry.
**Entry points:** Commission Dashboard; Trip Detail.
**Related screens:** Commission Detail.

> **Amended 2026-10-11, on shipping this screen (§3.7 Stage 1).** Built on the web as the
> **ledger**, the name the artboard (`A372_CommissionList`, "Commission ledger") and the
> schema use. One row per commission LINE, not per trip.
>
> **Five status chips, where the prototype draws four.** It has no Lost, and
> `commission_status` has five values; a line lost to a cancellation would have no way back
> onto the screen. Checkboxes, and none ticked means every status — the ledger opens on all
> of it. **Filters** are status, supplier (only suppliers that appear in the agent's own
> ledger) and travel dates on the trip's start date; "trip" is not a control but a URL
> parameter, set by **Trip Detail's cost card**, which links here and shows a removable
> "One trip" chip.
>
> **Lines on archived trips stay.** A commission line is a tax record (Data-Model §18.5
> keeps it even through erasure), so archiving a trip does not remove it from the ledger or
> the dashboard's totals; its title is plain text rather than a link, because the trip page
> will not open.
>
> **Stage 1 is read-only.** "Tap entry" is §3.7.3 (Stage 2) and the page says so under the
> table. **Export renders disabled with its reason**, for the audit reason §3.7.1's note
> gives, and ships with §3.7.3.
>
> **Amended 2026-10-11, Stage 2.** Each row now opens its line (3.7.3), archived trip or not.
> **Export is live**: it downloads exactly the filtered ledger, every page of it, in exact
> cents (the screens stay whole dollars), and each download writes one audit record with its
> filters and row count in the same database call that returns the rows (Data-Model §18.3).
> Notes are not exported. Cells that start like a spreadsheet formula are neutralised.
> **"Add line"** (3.7.4) sits beside it.

#### 3.7.3 Commission Detail / Edit
**Purpose:** View and edit a single commission record.
**Primary elements:** Trip link; supplier; gross booking value; commission rate; expected amount; payment terms (paid-at-booking / paid-after-travel); status; received amount; received date; notes.
**Key actions:** Edit; mark received; link to Inteletravel report.
**Entry points:** Commission List.
**Related screens:** Trip Detail.

> **Amended 2026-10-11, on shipping this screen (§3.7 Stage 2).** Built on the web, from
> `A373_CommissionDetail`. Departures, each on purpose:
>
> - **Expected is a read-out, not an input.** It is always gross × rate, computed by the
>   server; an editable box whose value is discarded would misstate what Save does.
> - **Payment terms are a choice plus a number of days** (Gyasi, 2026-10-11): after travel
>   or at booking, and how many days. The aside's "Expected hit" date comes from them — the
>   trip's end date or first booking, plus the days — and says why when there is no date yet.
> - **Mark received is its own form** (amount, processing fee, date, received or disputed)
>   and the only way a line reaches received or disputed. It shows expected − fee − received
>   as it is typed and suggests Disputed when that leaves a shortfall. The date cannot be in
>   the future.
> - **"Link Inteletravel row" renders disabled with its reason** until §3.7.6. The reference
>   itself is editable by hand.
> - **Added: "Remove line"**, offered only if the line was never invoiced, paid or given an
>   Inteletravel reference (Gyasi, 2026-10-11). A set-once stamp remembers, so editing a line
>   back to Expected does not make it removable again. Removal hides the line and keeps the
>   record; it is audited.
> - **Moving a Received or Disputed line back** to Expected, Invoiced or Lost clears its
>   recorded payment, so the form shows a warning and a **required** "clear the recorded
>   payment" checkbox; the server refuses the change without it.
> - Trip and client are not fields: a line belongs to the trip it was entered against. Both
>   sit in the header, with the trip one click away (unless archived).
>
> Every write records its audit entry in the same database transaction as the change.

#### 3.7.4 Add Commission Entry
**Purpose:** Manually add a commission expectation (e.g., for trips entered without API source).
**Primary elements:** Same fields as Commission Detail.
**Key actions:** Save.
**Entry points:** Commission List "Add"; Trip Detail.
**Related screens:** Commission Detail.

> **Amended 2026-10-11, on shipping this screen (§3.7 Stage 2).** A **page**, where
> `A374_AddCommission` draws a modal — the precedent 3.4.3 New Trip set. Its first field,
> "Linked trip", is a trip search that lands on `?trip=`; Trip Detail's cost card links
> straight there. With the trip fixed, **picking a supplier fills in what it knows**, into
> fields not yet typed in: the supplier's usual rate and terms, then — if the trip has
> bookings that name that supplier — their summed cost as gross and their rate. A new line
> starts Expected or Invoiced; it is never created as paid.
>
> **Production has no suppliers yet**, and no screen creates one. Gyasi's list loads by
> migration (decided 2026-10-11); until then the form says there is nothing to file against.

#### 3.7.5 Inteletravel CSV Import
**Purpose:** Bulk-import the periodic commission statement from Inteletravel.
**Primary elements:** File picker; field-mapping screen (CSV columns → platform fields); preview of matched and unmatched rows; "Import" CTA.
**Key actions:** Upload; map fields; import.
**Entry points:** Commission Dashboard; Reconciliation View.
**Related screens:** Reconciliation View.

> **Amended 2026-10-12, on shipping this screen (§3.7 Stage 3).** Built on the web at
> `/agent/commission/import`; no phone treatment (§3.7 has no phone artboards).
>
> - **CSV only** (Gyasi, 2026-10-11): Inteletravel gives a CSV download. The prototype's
>   "CSV / XLSX · ≤ 10 MB" becomes CSV up to 512 KB, and an Excel workbook is named as one and
>   refused with how to save it as CSV. Windows-1252 files (Excel's "CSV") read correctly.
> - **The two cards are two steps.** Upload stores the file and its rows; the statement then
>   has its own page, where both cards show and the column map is filled in from the
>   advisor's last statement first, then from the header names. Each column shows a sample
>   value, and an Auto or Manual chip as the artboard draws.
> - **A "paid on, for every row" date** appears when no column holds the paid-on date.
> - **Added: a list of past statements** under the cards (not in the artboard), the way back
>   to one left in review. The same file cannot be imported twice; discarding a statement
>   frees it.
> - **Nothing in the ledger changes at this step.** "Import 38 rows" reads the rows and runs
>   the matcher; the ledger changes only when the statement is marked reconciled (3.7.6).

#### 3.7.6 Reconciliation View
**Purpose:** Match imported Inteletravel rows against expected commissions in the platform.
**Primary elements:** Side-by-side list (Inteletravel row | platform match | confidence); auto-match indicator; manual-match action; unmatched rows section.
**Key actions:** Confirm match; manually match; flag discrepancy.
**Entry points:** Post-import; Commission Dashboard.
**Related screens:** Commission Detail.

> **Amended 2026-10-12, on shipping this screen (§3.7 Stage 3).** Built on the web at
> `/agent/commission/import/<id>`, as A376_Reconciliation draws it: one table (Inteletravel
> row | ledger match | confidence | amount | action), the rows that need a decision first.
>
> - **Matching, strongest first:** the row's reference is already on a line (high); it is a
>   booking's supplier confirmation number and that trip has one line for the supplier
>   (high); the supplier, the traveler's last name and an amount within a quarter of
>   expected all agree (medium, a suggestion the advisor must confirm). A ledger line can be
>   paid by one row only; a second row for the same booking is flagged as a duplicate (Gyasi,
>   2026-10-11: one row per booking).
> - **A row matching a line already Received or Disputed never changes it** (Gyasi,
>   2026-10-11). It shows as already recorded, with any difference named. This is also why
>   there is no MFA step-up here: Data-Model §18.4 asks for one only when an import changes a
>   paid line.
> - **The warning line is computed, not asserted:** the shortfall (expected − fee − received)
>   and, against the line's booked gross, the rate the payment works out to: the artboard's
>   "Sandals applied 14% not 15%".
> - **Resolve is its own page** (the artboard draws the button only): use the suggestion,
>   match a different unpaid line, create a new line on a trip the advisor picks (already
>   paid from the row; Gyasi, 2026-10-11), or set the row aside.
> - **"Mark as reconciled" is disabled, with its reason, while any row needs a decision.** It
>   asks for confirmation, says how many payments it records and lines it adds, and applies
>   everything in one transaction with an audit record per line. A line paid by hand since
>   it was matched is left as the advisor recorded it. "Flag discrepancy" is the disputed
>   status a short payment lands in.
> - **Change columns** reopens the map on a statement in review (clearing its decisions);
>   **Discard statement** throws it away before reconciling.

#### 3.7.7 Commission Forecast / Pipeline View
**Purpose:** Project commission revenue from pipeline.
**Primary elements:** Forecast chart; pipeline breakdown by stage; confidence weighting per stage.
**Key actions:** Adjust weighting.
**Entry points:** Commission Dashboard.
**Related screens:** Pipeline.

> **Amended 2026-10-13, on shipping this screen (§3.7 Stage 4).** Built on the web at
> `/agent/commission/forecast`, the fourth view under Commission; no phone treatment (§3.7 has
> no phone artboards). A377_Forecast's two cards. Gyasi's rulings (2026-10-12):
>
> - **Every open trip** (inquiry, proposal, booked, traveling), whatever its dates. Its totals
>   are the worklist's own (`agent_kpis`): the "Commission expected" tile shows the unweighted
>   total and the confidence, which this screen's caption repeats under the weighted total. The
>   artboard's "Next 12 months" chip reads "All open trips".
> - **The stages are the four trip statuses**, weighted per Data-Model §7.4. The artboard's
>   "Qualified" row is not a trip status and is not drawn.
> - **"Adjust weighting" saves**, after a preview of each stage's new amount, and is audited.
>   The same weights set the worklist's confidence, so it moves too. A save made from a page
>   that is out of date is refused, not applied over someone else's change.
> - **The cash-in calendar is the forecast by month**: each booking's weighted commission in
>   the month its supplier should pay (after travel or at booking, plus the supplier's days);
>   **60 days after the trip ends when no terms are on file**. Twelve months from the
>   advisor's own current month, with Overdue (due before today) first and Later / No travel
>   dates yet last when they hold money. A trip total set by hand, with no bookings behind it,
>   is counted under No travel dates yet. Money already received on a trip's ledger lines comes
>   off it, and the page says how much, so the calendar plus that note equals the forecast to
>   the cent.

---

### 3.8 Leads

**Phase:** P2, built ahead of the travel APIs (ruled 2026-10-21). **Web only** for the advisor:
the rail and tablet carry Leads; the phone gets the alert and a "New leads" count on its
worklist that points to the web (§3.2.1).

> **REVIVED 2026-10-21 IN A SMALLER SHAPE (grilled with Gyasi, "yes" to every recommendation).**
> The 2026-09-09 deferral is superseded. Gyasi's rule: anyone who asks for a quote is a
> client (a trip in `inquiry`, worked in 3.3 / 3.4 as before); anyone who only messages him
> without an account is a **lead**. The deferral had left that second person untracked: the
> "Message Gyasi" email never reached the platform. BRD §6.5 carries the ten rulings; the
> entity is Data-Model §11. What changed from the original five screens:
> - **3.8.1** lists messages, not quote requests: no search criteria, no SLA colour, no
>   bulk-archive.
> - **3.8.2** shows the messages and what the visitor was viewing; replying happens in Gyasi's
>   own email app, so there is no thread here, and no "assign" (P3).
> - **3.8.3 "Convert Lead to Trip" becomes "Invite to an account":** a lead converts to a
>   CLIENT, who then asks for trips.
> - **3.8.4** closes with a private reason (the lead never sees it) and adds Delete as spam.
> - **3.8.5 Lead Source Analytics moves to Reports as 3.11.9**, and 3.8.5 is now Add Lead.
>
> *(The 2026-09-09 note, kept as the record: "§3.8 IS DEFERRED, NOT DELETED. A quote request
> creates a Trip in `inquiry` status rather than a Lead, so nothing arrives in this workspace."
> That is still true of quote requests.)*

#### 3.8.1 Leads List
**Purpose:** Everyone without an account who has written to Gyasi, and where each one stands.
**Primary elements:** Status filter chips (Open = New + Contacted, the default; Converted;
Closed; All); rows newest message first: name, the start of their latest message, source,
"Already a client" label when it applies, status chip, and how long it has waited (New only).
"Add lead" button. Empty state in §2's voice.
**Key actions:** Open a lead; add a lead.
**Entry points:** Rail "Leads"; worklist "New leads"; the lead alert.
**Related screens:** Lead Detail, Add Lead.

#### 3.8.2 Lead Detail
**Purpose:** Everything about one lead, and the next step.
**Primary elements:** Name, email, phone, source, status, dates (first message, contacted,
converted or closed); every message, oldest first, each with what they were viewing ("About: a
Caribbean week", which page) and any campaign tags; for a converted lead, "Open client"; for a
closed one, the reason and private note.
**Key actions:** **Reply** (a `mailto:` to the lead with a subject, opening Gyasi's own email
app; the platform sends nothing); **Mark contacted** (sets the first-contacted date once);
**Invite to an account** (3.8.3); **Close** (3.8.4); **Reopen** (a closed lead goes back to
Contacted if it ever was, otherwise New); **Delete as spam** (3.8.4).
**Entry points:** Leads List; worklist; alert; a client's "First reached out as a lead" link.
**Related screens:** Invite to an Account, Close / Delete, Client Detail.
**Rules:** an "Already a client" lead offers "Open client" and none of the other actions.
Reopening fails politely if the same email already has another open lead.

#### 3.8.3 Invite to an Account
**Purpose:** Turn a lead into a client with a sign-in.
**Primary elements:** A small dialog prefilled from the lead: first name, last name (required
here, because a client record needs one), email. "Send invite" button.
**Key actions:** Send invite. It creates the client (as 3.3.9 does), sends the §3.9 invite, and
marks the lead Converted with the client linked. If the email is already a client's, it links
to that client and sends nothing.
**Entry points:** Lead Detail.
**Related screens:** Create Client (3.3.9), Account admin invite (§3.9).

#### 3.8.4 Close / Delete as Spam
**Purpose:** Set aside a lead that will not become a client, or remove junk.
**Primary elements:** Close: reason chips (Not a fit, No reply, Went elsewhere, Other) and an
optional private note (up to 500 characters). Delete as spam: a confirm that says it cannot be
undone.
**Key actions:** Close; delete.
**Entry points:** Lead Detail.
**Related screens:** Leads List.
**Rules:** a closed lead is deleted automatically 24 months after it closed. A deleted lead's
audit row keeps no name, email or message.

#### 3.8.5 Add Lead
**Purpose:** Record somebody who reached Gyasi another way: a call, a text, a referral, an email
to his own address.
**Primary elements:** First name, last name, email (required, because one open lead per email
is the rule), phone, source (Email, Phone, Referral, Social, Other), "What they're looking for"
(required, up to 2,000 characters).
**Key actions:** Save. An email already on an open lead adds the note to that lead; an email
already on a client record says so and offers "Open client" instead.
**Entry points:** Leads List.
**Related screens:** Lead Detail.
*(Was: Lead Source Analytics, now 3.11.9.)*

---

### 3.9 Login Support / Account Administration

These tools let the agent help less-technical clients with login issues.

#### 3.9.1 Client Account Management Screen
**Purpose:** Per-client admin actions.
**Primary elements:** Account status; last login; MFA status; active sessions; quick-action buttons (Send Reset Link, Send Magic Link, Verify Email, Lock Account, Merge Accounts).
**Key actions:** Trigger any admin action.
**Entry points:** Client Detail "Account admin".
**Related screens:** All sub-screens below.

#### 3.9.2 Initiate Password Reset (Agent → Client)
**Purpose:** Trigger a password reset email on the client's behalf.
**Primary elements:** Confirmation prompt; explanation (password not visible to agent); "Send reset link" CTA.
**Key actions:** Send.
**Entry points:** Client Account Management.
**Related screens:** Client Account Management.

#### 3.9.3 Send Magic Link Login
**Purpose:** Email a one-time login link to the client.
**Primary elements:** Expiration; one-time-use indicator; "Send" CTA.
**Key actions:** Send.
**Entry points:** Client Account Management.
**Related screens:** Client Account Management.

#### 3.9.4 Verify Email Manually
**Purpose:** Mark an unverified email as verified after out-of-band confirmation.
**Primary elements:** Confirmation prompt; audit-log notice.
**Key actions:** Verify.
**Entry points:** Client Account Management.
**Related screens:** Client Account Management.

#### 3.9.5 Lock / Unlock Client Account
**Purpose:** Temporarily prevent login (e.g., suspected fraud).
**Primary elements:** Reason field; "Lock" / "Unlock" CTA; audit-log notice.
**Key actions:** Toggle lock.
**Entry points:** Client Account Management.
**Related screens:** Client Account Management.

#### 3.9.6 Client Login Activity
**Purpose:** Review recent logins for fraud investigation.
**Primary elements:** Login timeline (date, IP, device, location); suspicious-event highlights.
**Key actions:** Filter; flag event.
**Entry points:** Client Account Management.
**Related screens:** Audit Event Detail.

#### 3.9.7 Merge Duplicate Accounts (Agent View)
**Purpose:** Same flow as 3.3.11 but accessed from the Login Support area.
**Primary elements:** As in 3.3.11.
**Key actions:** Merge.
**Entry points:** Client Account Management.
**Related screens:** Client Detail.

> **Ruled 2026-10-16 (grilled with Gyasi, "yes" to every recommendation). Web only.** The
> phone's Client Detail gets nothing from §3.9; these are rare, careful desk tasks. Built in
> two PRs: **PR 1** is 3.9.1 to 3.9.6 plus the invite, **PR 2** is merge (3.9.7 / 3.3.11).
>
> **Where it lives.** Client Detail's disabled "Account admin" tab becomes a live seventh tab:
> A391's status panel (account, email, MFA, last sign-in, active devices) and its quick
> actions, each opening A39x's confirm dialog. Login activity (3.9.6) is a section of that
> tab, not its own page. Merge is a full page, `/agent/clients/[id]/merge` (A3311), opened by
> Client Detail's Merge button and the tab's Merge action, because a field-by-field picker
> needs room.
>
> **Security floor for every action.**
> - Every §3.9 Edge Function refuses unless the advisor's session is **aal2**. Verify email and
>   merge also need the second factor **within the last 15 minutes** (`requireRecentMfa`).
>   An advisor with no factor sees "Set up two-step sign-in first" and a link to `/mfa/setup`.
>   (Server-side MFA for every OTHER agent function is a separate follow-up; today only the
>   web proxy nudges.)
> - Ownership: the client must be the caller's and not `merged_into`, the same rule every
>   agent write uses.
> - Every action writes an `audit_event` row. Nothing a client can use to sign in (a link, a
>   token hash, an OTP) is ever shown to the advisor, returned to the browser, logged, or put in
>   an audit row. The server asks GoTrue to MAKE the link (`generateLink`) and mails it itself.
> - **3 sign-in emails per client per hour** (reset, magic link and invite together), counted
>   from `audit_event`. The button says why it is paused. Sending through our own mail means
>   GoTrue's project-wide `email_sent` limit does not apply to these.
>
> **The actions.**
> - **Client with no sign-in yet**: the tab says "Hasn't signed in yet" and offers only
>   **Send an invite**. It creates their sign-in (`generateLink` type `invite`, carrying this
>   client's `agent_id` and name) and mails our invite. Accepting it confirms the email, so the
>   existing adoption trigger binds the new sign-in to this record. Refused when another
>   unclaimed client has the same email, because adoption would then match nothing (the
>   advisor is sent to Merge). This replaces the "arrives with §3.9.3" invite deferral.
>   **It never binds a sign-in someone else made:** generateLink reuses an existing unconfirmed
>   user, so the bind requires no password and only the email identity (pre-hijack guard,
>   review 2026-10-16).
> - **3.9.2 Send reset link** and **3.9.3 Send magic link**: our IONOS email (§3.10 Stage 4
>   sender) names the advisor ("Gyasi sent you this link because you asked for help signing
>   in. If you didn't ask, you can ignore it."). Links last **1 hour**, GoTrue's one
>   `otp_expiry` for every email code (A392's "30 minutes" and A393's "15 minutes" were
>   corrected). The link lands on a new `/auth/confirm` PAGE with one button, and the token hash
>   is spent only when a person presses it (a server action calling `verifyOtp`), never on a
>   GET, because mail scanners open every link and would use it up first (review 2026-10-16).
>   Admin-made links are not PKCE, so `/auth/callback` cannot finish them. **Reset is
>   hidden for a client whose only sign-in is Google** ("Signs in with Google");
>   magic link still works for them.
> - **3.9.4 Verify email**: requires a written note of how the advisor confirmed it (at least
>   20 characters), kept in the audit row, which is written before GoTrue is called. Refused
>   when the sign-in address and the record's address differ. Confirming clears a password typed at sign-up (Data-Model §5.1.1), so the dialog tells the advisor to send a reset next. **Refused when the email matches a DIFFERENT client
>   record**: confirming an email fires the adoption trigger, which would bind this sign-in to
>   that other record and its trips. The refusal points to Merge.
> - **3.9.5 Lock** needs a reason (kept in `account.locked_reason`, never shown to the client).
>   It **signs them out everywhere**: GoTrue ban (blocks sign-in and refresh), their
>   `auth.sessions` rows deleted, and `requireUser` refuses a locked account on every Edge
>   Function at once. A browser already signed in can still READ its own data until its access
>   token expires (up to an hour); it cannot change anything. No email to the client: if
>   someone else is in the account, an email would tip them off. **Unlock** reverses all of it
>   and also needs a reason. A395's "Existing sessions remain" was corrected.
> - **Sign out everywhere**, separate from Lock, for "I lost my phone": ends every session,
>   audited, no fresh MFA.
> - **3.9.6 Login activity**: **successful sign-ins only**, the last **90 days** (`auth_event`
>   keeps everything for now; a retention job is a later follow-up). Date, device (parsed from
>   the user agent) and IP. **No location**: there is no geo-IP service, adding one is a new
>   vendor that receives client IPs, and the business is North America only (A396's Location
>   column was removed, as §3.3's sessions note already did). Failed password attempts never
>   open a session, so catching them would need GoTrue's audit log or an auth hook; deferred.
>   **Flag** marks one sign-in as suspicious (highlighted, audited, can be cleared). It never
>   locks anything by itself, because automation locks real clients out over hotel Wi-Fi. No
>   row is highlighted automatically.
> - **The locked client's message.** "This account is on hold." keeps its wording; its
>   "Message Gyasi" link (to a `/support` page that never existed, and a locked client cannot
>   sign in to message anyone) becomes **"Email Gyasi"**, a mailto to info@, on web and phone.
>
> **How sign-ins get recorded.** A trigger on `auth.sessions` INSERT (GoTrue opens one row per
> sign-in by any method, password, OAuth, magic link or invite) writes a `login_success`
> `auth_event` with the session's IP and user agent and sets `account.last_login_at`. Checked
> 2026-10-16 that the hosted database grants `postgres` TRIGGER on `auth.sessions`, as it does
> on `auth.users`, where the sign-up triggers already run.
>
> **Merge (PR 2), ruled now.** You pick the record to KEEP; the other becomes `merged_into`
> pointing at it and is never deleted. **Everything** attached moves: trips (commission rides
> with them), conversations, notes, companions (both links), documents, travel documents and
> any retired card rows. The two general (no-trip) threads become one: the retired record's
> messages move into the kept thread in time order and the empty thread closes. **Sign-ins:**
> one moves if only the retired record has it; if both records have one, the kept record's
> stays and the other is locked with the reason "Merged into <name>" (its email in the audit
> row). **Fields:** each defaults to the kept value, falls back to the retired value when the
> kept one is empty, and can be flipped; travel preference follows the same rule (one row per
> client). The email is pinned to the surviving sign-in's email when there is one. The confirm
> step shows the merged preview and counts ("3 trips, 2 conversations, 5 notes") with fresh
> MFA; no typed name. **No undo**: the audit row keeps every field value from before, so a
> mistake can be fixed by hand. **No email to the client.** A397's "trips & cards roll up" and
> "Best done on desktop" stand (web only anyway).
>
> **Merge built 2026-10-16 (PR 2), on the web.** `/agent/clients/[id]/merge`, A3311. The record
> in the URL is the one KEPT; `?with=` names the one merging in, and "Keep this one instead" is
> the other record's own merge page. Without `?with=` the page lists likely duplicates in the
> same book (same email, same phone digits, a similar name) and offers a search. Client
> Detail's Merge button and the Account admin tab's Merge tile (also on the "Hasn't signed in
> yet" card, the commonest duplicate) open it, and the "arrives with §3.9" deferral is gone.
> Where the build differs from the artboard, and why:
>
> - SOURCE / TARGET read **"Merging in" / "Keeping"**, so the words say which record survives.
> - Each detail is **one choice between the two values** (a radio pair), not the artboard's
>   Source / Target / "Both → keep target" chips, because the ruling is "kept value, else the
>   retired one, flippable". The artboard's **"Merge" chip for tags (a union) was not ruled**,
>   so tags pick one side like every other detail. Only details that differ are drawn; the
>   rest are one line ("4 more details are the same on both").
> - "Preview merged record" and "Merge clients" became one **Review the merge** button: the
>   confirm step IS the preview (the record you'll have, the counts, the sign-in plan, no undo,
>   no email).
> - The **card tables** the ruling lists were dropped by §3.6 (2026-10-16), so nothing of theirs
>   is left to move. `testimonial` and `client_invite` also point at a client and move too; a
>   live invite to the retired record is revoked.
> - Refused with a sentence: keeping an **archived** record (restore it first), and a merge
>   that would leave **more than 12 companions** (the existing cap). A companion that is the
>   other record itself is closed by the merge.
> - The general thread: the advisor's unread count carries over (a client message they had not
>   read stays unread) without queuing a new push; the client's is not raised, so no reply
>   email is queued. A locked sign-in's pending reply emails are cleared. A sign-in that moves
>   over while locked stays locked, and the confirm step says so.
>
> **Owed by Gyasi before release:** point Supabase Auth's own mail (sign-up confirmation, the
> client's own "Forgot password") at IONOS in the dashboard, as `docs/Email-Provider-Review.md`
> Q3 already decided. The steps are in the PR 1 description. It does not block the build: the
> emails an advisor triggers already go through our IONOS mail.

---

### 3.10 Messaging & Templates

#### 3.10.1 Agent Inbox
**Purpose:** All client messages.
**Primary elements:** Filters (unread, by client, by trip); list rows (client, last message, trip, timestamp, SLA indicator); search.
**Key actions:** Open thread; bulk-archive.
**Entry points:** Nav "Messages".
**Related screens:** Conversation Thread (Agent View).

> **Built 2026-10-13 (§3.10 Stage 1), on the web.** `/agent/messages`, master-detail from
> `lg` as A3101_AgentInbox draws it: the list beside the open thread, one pane at a time below
> `lg`. Gyasi's rulings (2026-10-13): **in-app first** (email is Stage 4, nothing here sends
> one), and the artboard's "past SLA" is **Overdue: one business day, Sundays never count**,
> so a day of rest never reads as late. A thread is overdue when the client spoke last and it
> is past the end of the next business day after their first unanswered message, in the
> advisor's zone. An internal note does not answer anyone. (Gyasi confirmed the edge cases on
> 2026-10-21: a Monday 12:05 AM message is due at the end of Tuesday, about 48 hours, and an
> 11:55 PM one about 24 hours.)
>
> - **Filters are links**, so a filtered inbox is a URL: Unread, Overdue, an Archived view,
>   and a search over names, trips and every message body (notes included). The artboard's
>   "By client" / "By trip" chips arrive as the filters Client Detail and Trip Detail link in
>   with, shown as removable chips.
> - **Bulk-archive** is a checkbox per row and one bar. The archive is the **advisor's own**
>   (`conversation.agent_archived_at`): the client keeps the thread, and their next message
>   brings it back to the inbox. `conversation.archived_at` would have removed it for them.
> - **Doors that went live:** the rail's Messages, the worklist's "Recent messages" rows,
>   Client Detail's Message button and its threads tab, and Trip Detail's Messages tab ("Open
>   in Messages"). "Send a reminder" waits for templates (Stage 2). **Since Stage 2** the
>   inbox header also links to the template library (§3.10.4), and Trip Detail's Payments
>   "Remind the client" is live (§3.4's payments note).
> - **No phone treatment yet**: Messages is one of §6.6's four agent tabs, and Stage 3 builds
>   it (read and reply, internal notes too; Gyasi, 2026-10-13), artboards first.
>
> > **Stage 3 settled 2026-10-14 (grilling, Gyasi).** The phone's Messages tab: an inbox with
> > visible search, Unread and Overdue chips, an Archived link and no bulk select; more threads
> > load on scroll; pull to refresh and a reload on return (no live feed). The thread header
> > carries the client, trip, an Overdue or "Reply by" chip, Open trip (or Open client) and
> > Archive, which is the only archive on the phone (no swipe). A Reply / Note toggle sits above
> > the box, with the web's dashed note look. No template picker. Client attachments by name
> > only. The tab shows a badge of unread threads, and the Worklist, Client Detail and Trip
> > Detail doors go live. `agent-message` joins `contracts/openapi.yaml`. The frames to draw
> > are specified in `design/briefs/agent-messages-phone.md`.
>
> > **Built on the phone 2026-10-15 (§3.10 Stage 3).** Messages is the third live tab, with a
> > badge of unread threads. Inbox (3.10m.1), thread (3.10m.2, Reply / Note) and new message
> > (3.10m.3) follow `design/source-prototype/screens/agent-messages-mobile.jsx`, drawn locally
> > from A3101/A3102. The Worklist's "Recent messages" rows, Client Detail's threads tab and its
> > new "Message Kai" button, and Trip Detail's "Open in Messages" all open the thread (or a new
> > one). The phone reads the same SQL as the web and writes through `agent-message`, whose
> > three ops are now in `contracts/openapi.yaml` with generated Kotlin types. The traveler's
> > and advisor's threads share one bubble and day separator (`ui/components/ChatParts.kt`).

#### 3.10.2 Conversation Thread (Agent View)
**Purpose:** Threaded message view from the agent side.
**Primary elements:** Thread header (client, trip link); message bubbles; templated-reply picker; attachment; internal-note toggle (only agent sees); send.
**Key actions:** Send; attach; insert template; add internal note.
**Entry points:** Agent Inbox; Client Detail; Trip Detail.
**Related screens:** Template Picker.

> **Built 2026-10-13 (§3.10 Stage 1), on the web.** `/agent/messages/[id]`, A3101's right pane.
> Bubbles swap sides from the traveler's view: the advisor's on the right. **An internal note
> is a dashed, tinted card labelled "only you can see this"** every time, and it moves nothing
> the client can read: not their inbox preview, not the time, not their unread count. A reply
> moves all three. Opening a thread reads it (the advisor's unread count clears), and the
> traveler's own count now clears when THEY open it, on web and mobile; until the advisor could
> reply nothing raised that count, so nothing cleared it.
>
> - **"Message client"** (`/agent/messages/new`) goes straight to the client's live thread for
>   that trip (or their general thread) when there is one, and otherwise starts it on send. A
>   thread cannot start with an internal note: the client would see a thread with nothing in it.
> - **Since Stage 2 (2026-10-14):** "Insert template" opens the picker (§3.10.3) from the reply
>   box, in reply and note modes, and Send refuses a message that still holds a merge field.
> - **Not yet:** attaching a file from the advisor's side, and
>   opening the client's attachments, which are listed by name (nothing on the advisor's side
>   can open a document yet). When the client has no login, the reply box says they will see it
>   once they do.

#### 3.10.3 Template Picker
**Purpose:** Insert a templated message into a conversation or as a new email.
**Primary elements:** Searchable template list; preview with merge-field substitution.
**Key actions:** Insert; edit before send.
**Entry points:** Conversation Thread "Insert template"; Send Proposal.
**Related screens:** Template Library.

> **Settled 2026-10-14 (§3.10 Stage 2 grilling, Gyasi), web only.** A dialog over the reply
> box, as A3103 draws it: the list on the left, the preview on the right, merged with the
> REAL client and trip of the thread it was opened from.
>
> - **Entry points:** the reply box's "Insert template", in reply mode AND internal-note mode;
>   and Trip Detail's Payments tab "Remind the client" (see §3.4's payments note), which opens
>   that trip's thread with the picker already open on Payment reminder. **Send Proposal is
>   not an entry point yet**: proposals are §3.5's, and nothing there sends through a template.
> - **The list** is grouped by category, A to Z inside each group, with one search box over
>   names, tags and body text. A "Manage templates" link goes to the library.
> - **Merge fields are a fixed set** (Data-Model §12.4). When one has no value (a general
>   thread has no trip, an inquiry may have no dates, `payment.*` only fills from the Payments
>   door), the preview names what is missing and **"Insert as-is" is off**. "Insert & edit"
>   still works and leaves the raw `{{token}}` in the reply box, and **Send refuses while any
>   token is left**, on the web and again in `agent-message`. A client never reads "your trip
>   on ." or a raw token.
> - **Inserting never replaces what was typed.** An empty box gets the template; a box with a
>   draft gets it at the cursor.
> - **No picker on the phone** (Stage 3): the phone's Messages tab replies and adds notes,
>   and templates stay web-only.
> - **What is sent is plain text.** The message stores the merged words only, with no link
>   back to the template, so editing a template never changes a message already sent.

> **Amended 2026-10-16 — `{{payment.link}}` joins the merge fields (§3.6 reshaped).** The
> fixed set gains `{{payment.link}}`: the pay link on the same milestone that fills
> `{{payment.label}}`, `{{payment.amount}}` and `{{payment.dueDate}}` (Data-Model §12.4). Like
> the other `payment.*` fields it fills only from the Payments doors: §3.4.15 "Remind the
> client" and §3.6.2 Send Payment Link. When the milestone has no link, the preview names it
> as missing, "Insert as-is" is off, and Send refuses while the raw token is left in. The
> link is inserted as the full `https://` address, so it is tappable in the client's thread.

#### 3.10.4 Template Library
**Purpose:** Manage reusable email/message templates.
**Primary elements:** Template list grouped by stage (Lead Response, Proposal, Booking, Pre-Trip, Post-Trip, Payment Reminder); "Create new template" CTA.
**Key actions:** Create; edit; archive.
**Entry points:** Nav "Templates" (under Settings).
**Related screens:** Template Editor.

> **Settled 2026-10-14 (§3.10 Stage 2 grilling, Gyasi), web only.**
> `/agent/messages/templates`, not `/agent/templates`, which is §3.4.13's trip templates. The
> artboard draws it under the Messages tab, and the nav rail does not change (§6.4). The
> doors are a "Templates" link in the inbox header and the picker's "Manage templates".
>
> - **Grouped by the seven categories** in Data-Model §12.4 (Lead response, Proposal,
>   Booking confirmation, Pre-trip, Post-trip, Payment reminder, Other), with empty groups
>   hidden. The artboard's merged "Pre / post" group is two groups.
> - **Cards show "Last edited", not "Used 42×".** An honest count would need each message to
>   store the template it came from, and messages store only their words.
> - **Archive, never delete**, with an Archived view and Restore. The artboard's copy icon is
>   **Duplicate**, which makes "Copy of …" in the same category.
> - **Seven starters** arrive by migration for every advisor who exists when it deploys: lead
>   response, proposal, booking confirmation, pre-trip 14 day, pre-trip 7 day, post-trip
>   (a "welcome home" note; there is no survey) and payment reminder (paying the SUPPLIER,
>   never us, BRD §10.5). Copying starters to an advisor added later waits for P3.

#### 3.10.5 Template Editor
**Purpose:** Compose or edit a template.
**Primary elements:** Subject; body (rich text with merge fields); preview with sample data; tags.
**Key actions:** Save; preview; archive.
**Entry points:** Template Library.
**Related screens:** Template Library.

> **Settled 2026-10-14 (§3.10 Stage 2 grilling, Gyasi), web only.**
> `/agent/messages/templates/new` and `/agent/messages/templates/[templateId]`, A3105's two
> panes: the form on the left, a live preview on the right.
>
> - **Plain text, not rich text.** The artboard's body is a plain textarea and a chat bubble
>   shows plain text. The column keeps its `body_markdown` name; rich text is decided with
>   email in Stage 4.
> - **No subject field until email.** In-app messages have no subject line. The column stays.
> - **A category dropdown** beside the name: the artboard shows the category only in the
>   breadcrumb, and something has to set it.
> - **Merge fields are chips** that insert at the cursor. **An unknown token blocks Save** and
>   is named (`{{client.firstname}}`, lowercase n, would never match anything).
>   **Since 2026-10-16** the chips include `{{payment.link}}` (§3.10.3), and the fixed sample
>   preview shows a made-up supplier address for it (for example
>   `https://www.example-cruise.com/pay`), never a real one.
> - **The preview uses a fixed sample** (Jordan Hayes, Nassau, Aug 12 – 19), never a real
>   client: writing copy is no reason to put a real traveler's name on screen. The picker is
>   where real data merges.
> - **Tags are free-form**, suggesting tags already used. There is no tag filter; search
>   covers tags.
> - **Explicit Save, no auto-save.** Auto-save would change what the picker inserts while a
>   template is half-written. Leaving with unsaved changes asks first.
> - **Limits:** a name of 1 to 80 characters; a body no longer than one message (8,000), so a
>   template can never be too long to send.
> - **No audit rows.** Templates hold no client data, so they are outside Rule 3's sensitive
>   tables; the messages they produce are recorded the usual way.

#### 3.10.7 Message Notifications (§3.10 Stage 3b: web and Android built; iOS after Xcode)
**Purpose:** Tell the advisor a client has written, on the web and the phone, and let them answer
from the phone's notification.
**Primary elements:** System notification (client, trip, first line); Reply and Mark read on the
phone; a "Get notified when clients write" card in the inbox.
**Key actions:** Reply (phone); open the thread; mark read; turn notifications on.
**Entry points:** A new client message.
**Related screens:** Agent Inbox; Conversation Thread (Agent View); Agent Notification
Preferences (3.12.3).

> **Settled 2026-10-15 (grilling, Gyasi). Built as Stage 3b, after the phone Messages tab.**
> Frames: A3107 (web) and 3.10m.5 to 3.10m.8 (phone) in `design/source-prototype/screens/
> agent-notifications.jsx`, drawn locally (the canonical design project is out of sync).
>
> - **Only a new client message notifies**, to its advisor. Never an internal note, never the
>   advisor's own reply. Other events, and travelers' push, reuse the plumbing later.
> - **Locked screen: the client's name only.** Unlocked: the trip and the first line.
> - **Phone: Reply in the notification, plus Mark read.** A notification reply is always a reply,
>   never a note. **Web:** browsers do not reliably offer a reply box in a notification, so a
>   click opens the thread with the reply box ready; Mark read where the browser draws buttons.
> - **A failed reply** reads "Didn't send. Tap to try again", and the words wait as a draft in
>   that thread.
> - **One notification per thread**, updated by the next message; reading the thread on any
>   device clears it on every device. Signing out stops that device's notifications at once.
> - **Rest hours:** silent 9pm to 7am in the advisor's zone and all of Sunday, then one 7am
>   summary. The setting to change it arrives with §3.12.3.
> - **Permission is asked from an inbox card**, never on launch.
> - **Services:** Firebase Cloud Messaging for Android (a new SDK: security review first), the
>   browsers' standard Web Push with our own keys for the web, Apple's push service directly for
>   iOS. **Android and web first; iOS once Xcode is installed.**
>
> **Built (web, Stage 3b PR 1, 2026-10-15).** The queue is `push_outbox` (Data-Model §12.7),
> filled by a trigger on the advisor's unread count, so none of Stage 1's audited writes changed.
> `push-dispatch` runs every minute from pg_cron; `push-device` turns a browser on and off.
> Choices made in the build, within the rulings above:
>
> - **Locked screen on the web is the system's call.** A browser cannot tell whether the screen
>   is locked, so the web notification carries the trip and first line, and the operating
>   system's own lock-screen privacy setting decides what shows. The phone (PR 2) applies the
>   name-only rule itself.
> - **"Not now" is per browser**, like the permission. A browser that was refused permission
>   before never sees the card again, because the browser will not ask twice.
> - **"Mark read" reads up to the message the notification named**, never further, so a newer
>   message stays unread.
> - **Reading clears the phone, not other browsers.** Browsers expect every push to show
>   something, and Safari can revoke a subscription that sends silent ones, so no dismiss is
>   sent to the web. A web notification already answered elsewhere is the advisor's to swipe.
> - **An archived advisor is told nothing**, as they can read nothing.
> - **A card number a client types** shows in a notification as "•••• 4242" only.
> - **A refused card number is never drawn back (web).** When a message, internal note,
>   automatic reply (§3.12) or lead note (§2.0.12, §3.8) does not send and holds what looks like
>   a card number, the page comes back with a kind note and that box empty. Any other draft that
>   does not send stays in the box.
>
> **Built (Android, Stage 3b PR 2).** FCM carries only the thread id and a count; the phone
> reads the name, trip and first line over its own session (fetch on receipt), and falls back
> to "New message" if that read fails. Locked: "New message from Jordan Hayes · Unlock to read
> it." Reply sends a reply (never a note) up to the message the notification showed; a failed
> one says "Didn't send. Tap to try again" and its words wait as the thread's draft. Mark read
> reads up to that message. Reading anywhere dismisses it on the phone, and the 7am summary
> goes once nothing is unread. The summary on the phone says "…wrote while you rested": it
> cannot tell when the messages came, so it never claims "overnight". The card's "Turn on" asks
> Android 13+'s permission only then; after two refusals the card offers "Open settings"
> instead. A failed reply's draft stays saved until a send succeeds and keeps its message id, so
> resending it can never reach the client twice. Notification state is excluded from backups,
> and sign-out clears it.
> - **Only the browsers' own push services** may be a device's address (Google, Mozilla,
>   Microsoft, Apple). Anything else is refused at registration and again at send.

> **Stage 4 (email) settled 2026-10-16 (grilling, Gyasi); not built.** The advisor's reply
> reaches the client by email as well as in the app: the full message (card numbers masked),
> branded HTML with a plain-text part, sent about five minutes later only if the client has not
> read it in the app, held for the client's rest hours, from "Gyasi at Story-Tail Adventures" on a
> new app-only IONOS mailbox at `adventures.story-tail.com`. **The client can answer by
> replying**: a per-thread reply address, the mailbox's own `info+<token>@` plus address, puts the
> reply in the thread; the app reads that mailbox over IMAP every two minutes (Gyasi, 2026-10-16:
> not Resend). Attachments by name only. Each email has a "Stop emailing me about
> messages" link. Supabase Auth mail moves to the same SMTP. Comparison, security review and
> every ruling: `docs/Email-Provider-Review.md`. **On the advisor's thread** (web and phone): an
> "Emailed" mark under each reply an email carried, and, for a client who cannot sign in, a line
> above the reply box saying replies won't reach them by email (Gyasi, 2026-10-16; Data-Model §23).

#### 3.10.6 Bulk Send (Future)
**Purpose:** Mass-message a segment of clients (e.g., "Hot deals this month").
**Primary elements:** Recipient segment builder; template picker; preview; send.
**Key actions:** Send.
**Entry points:** Reports Hub; Client List bulk action.
**Related screens:** Template Library.

---

### 3.11 Reporting

> **Ruled 2026-10-21 (grilled with Gyasi, "yes" to every recommendation, Q1 to Q17).** P1, and
> the last agent section before the production release (group trips excepted). **Web only:**
> the phone gets no Reports door, which supersedes the "summary KPIs" mobile rows in §4.4 and
> the responsive table for 3.11. Shipped in three PRs after these docs: **PR 1** the hub,
> Revenue by Month, Commission by Supplier and Top Destinations; **PR 2** Client Lifetime
> Value, the Funnel and Pipeline Value (Pipeline drawn as a local artboard first); **PR 3**
> the Export Center.
>
> **Shared rules.**
> - **Charts are drawn by hand** (MUI boxes and SVG), the way `CommissionTrendChart` already
>   is: no chart library. Every chart has a plain table of the same figures under it, which
>   is also what a screen reader and the CSV read.
> - **One period filter on every report over a period:** chips for *Year to date*, *Last 12
>   months* and *This quarter*. Calendar years, in the advisor's own time zone. No custom date
>   range except in the Export Center. Two reports are not over a period and have no chips
>   (Gyasi, 2026-10-21): **Client Lifetime Value** (lifetime; it filters by cohort instead) and
>   **Pipeline Value** (what is open today).
> - **"First booked" is one rule:** a trip's earliest move in `trip_status_history` to booked,
>   in progress or completed (the stage write lets an advisor skip `booked`). Revenue, the
>   Funnel's days to book and LTV's cohort all use it.
> - **Stage dates come from `trip_status_history` only.** It has no backfill: a trip that
>   changed stage before 2026-09-19 has no date for that change, and none is made up. Reports
>   that read stage dates carry one quiet line: "Tracking began Sep 19, 2026."
> - **Year over year appears only once there is a last year.** The YoY toggle and any "vs last
>   year" chip stay hidden until a prior-year month in the period has data. A number-shaped
>   hole reads as a broken number (the same rule as §3.2.1's dropped deltas).
> - **Every report's Export downloads that report's own table as CSV**, for the period on
>   screen, and writes an `audit_event` row. It does not jump to the Export Center.
> - **A download starts only from one of our own pages** (amended 2026-12-22, this section and
>   §3.7.2): the Export buttons and the Export Center's form. A typed address, a bookmark or a
>   link in an email gets a short note that points to the Export button, and nothing is
>   exported or recorded.
> - **Trip-grain reports count the advisor's own trips, not archived ones**; the
>   ledger-grain ones follow the ledger. Money is USD only (BRD §3), so no report scopes or
>   labels by currency beyond the one code.
>
> **3.11.1 Hub.** A grid of seven tiles: the six reports and the Export Center. **No
> favorites and no recent list** (one advisor, seven tiles; a table to star them is not worth
> it). The artboard's seventh "Time-to-book" tile has no screen of its own: average days to
> book is a figure on the Funnel (3.11.6). The nav rail's Reports item goes live.
>
> **3.11.2 Revenue by Month.** Story-Tail never charges clients, so its own income is
> commission. The report has a two-way toggle: **Booked value** (default), the gross value of
> trips by the month they were FIRST booked (the first move to booked, in progress or
> completed, so a trip entered straight as completed still counts; a trip that goes booked,
> back, and booked again counts once, in its first month; trips now cancelled, or moved back to an earlier stage, are
> left out, Gyasi confirmed 2026-10-21); and **Commission received**, ledger money by the month it
> arrived (`commission.received_at`), which is the tax-prep figure. Bars per month for the
> period, a total, and the table under it.
>
> **3.11.3 Commission by Supplier.** Reads the stored **ledger**, never the forecast. The
> period filters on travel dates, the same as the ledger screen and its export. Each supplier
> row shows **Received** and **Still owed** (expected plus invoiced) with a bar. Disputed and
> lost lines are left out and counted in a footnote, which also names any money already
> received on them (Revenue's "Commission received" counts that money, so it must not vanish
> here). A row opens the ledger filtered to that
> supplier. Removed lines (`commission.archived_at` set) never count; lines on an archived
> trip still do, as they do on the ledger, because the money was real.
>
> **3.11.4 Top Destinations.** Counts booked, in-progress and completed trips; the period
> filters on travel start date. A trip with several stops counts once in each place, and its
> value is split evenly across them so the column still adds up to the trips' total. Ranked
> by value, with trip count. **No map:** the artboard's pins sit on a stock photograph, and a
> real map needs a tile provider (a new third-party service and a security review).
>
> **3.11.5 Client Lifetime Value.** Lifetime value is the same expression Client Detail
> already uses (the client's committed trips), with a commission column beside it. Cohort is
> the quarter of the client's first booked trip, shown as a column and a filter (chips: All
> clients, each quarter newest first, and "Before tracking" for a client with any booking
> from before Sep 19, 2026, since their first booking is that one). No period chips and no cohort grid. Rank is over the whole book, so a
> cohort filter keeps each client's true rank. A row opens Client Detail. `client.lifetime_value_cents`, which nothing ever wrote,
> is dropped (Data-Model §6.1).
>
> **3.11.6 Conversion Funnel.** Stages **Inquiry → Proposal → Booked → Travelled**. There is no
> Lead or Qualified stage: a quote request is a trip (decided 2026-09-09). The funnel follows
> the trips CREATED in the period. A trip counts in every stage up to the furthest it reached,
> so one entered straight as booked still counts as an inquiry. A cancelled trip is drop-off
> at the stage it reached. "Booked" includes trips traveling now (in progress); "Traveled" is
> completed. A trip's stage is the furthest it EVER reached, so one moved back after travel
> still counts as traveled here, though Revenue (which reads its status now) leaves it out.
> Each stage's drop is split into **still open** (not a loss yet)
> and **cancelled**. Average days from inquiry to first booking shows here with its sample
> size, over the period's trips, by the "first booked" rule above.
>
> **3.11.7 Pipeline Value.** The artboard only repeated the funnel, so A3117 was drawn
> locally on 2026-10-21 and Gyasi approved it the same day. Two tiles (open pipeline at full
> value, and weighted), then **By stage** (trips, value, weight, weighted) and **By travel
> month** (weighted value by the month each trip starts, this month and the eleven after; a
> trip traveling now counts this month; an open trip whose start date passed without it
> moving on is a "Start date passed" row, set apart rather than inflating this month (review,
> 2026-10-21); then "Later" and "No travel dates yet" rows, so nothing open is dropped). No period chips. **"Adjust weights" edits in place**: it is
> §3.7.7's own weights card, over gross value here, saving the same `pipeline_weight` rows,
> so the commission forecast and the worklist's confidence move with it. One set of weights.
>
> **3.11.8 Export Center.** **CSV only:** Excel opens it, and a real `.xlsx` needs a new
> library and a review. Files are built on demand and downloaded at once, so no client data
> sits in a bucket. **Recent exports** are read from the `audit_event` rows every export
> already writes; "Run again" repeats one with the same settings. Nothing expires. Four types:
> **Commission ledger**, **Trips** (dates, stage, value, commission), **Payment milestones**
> (the supplier pay schedule, paid or not) and **Clients**. A Clients export carries contact
> details (email, phone, mailing address) only when "Include contact details" is checked; it
> starts unchecked. Every export is audited.
>
> **Built 2026-10-21 (PR 3).** A From/To range, inclusive, defaulting to Jan 1 to today, with
> one line under it saying what the dates mean for the type chosen:
> - **Commission ledger:** §3.7.2's own export, by travel start (it audits as
>   `commission.exported`).
> - **Trips:** by travel start, at every stage, cancelled ones too (the books should show what
>   fell through); archived trips are out.
> - **Payment milestones:** by due date. The pay link leaves as its site name only, and the
>   advisor's free-text paid note is not exported.
> - **Clients:** **the whole list, no dates** (a client list filtered by the day each was
>   added would quietly drop every older client). The contact box shows only for Clients and
>   resets when the type changes.
>
> **Recent exports** list the advisor's last 20 `report.exported` and `commission.exported`
> audit rows, each report's own Export included: what was exported, its dates, how many rows,
> and when, on the advisor's clock. "Run again" repeats the same settings, contact switch
> included (the line says "with contact details"). The form is a plain GET to the download
> route, so it works with no script; a new download shows in the list on the next visit.

#### 3.11.1 Reports Hub
**Purpose:** Entry point to every report.
**Primary elements:** Tiles for each report; favorites; recent.
**Key actions:** Open report.
**Entry points:** Nav "Reports".
**Related screens:** All report screens below.

#### 3.11.2 Revenue by Month
**Primary elements:** Line/bar chart; year-over-year toggle; export.
**Key actions:** Filter; export.
**Related screens:** Reports Hub.

#### 3.11.3 Commission by Supplier
**Primary elements:** Bar chart; table; export.
**Key actions:** Filter; export.
**Related screens:** Commission List.

#### 3.11.4 Top Destinations
**Primary elements:** Ranked list with trip count and revenue; map visualization.
**Key actions:** Filter; export.
**Related screens:** Trip List.

#### 3.11.5 Client Lifetime Value
**Primary elements:** Client ranking; cohort analysis; export.
**Key actions:** Filter; drill into client.
**Related screens:** Client Detail.

#### 3.11.6 Conversion Funnel
**Primary elements:** Funnel chart (Lead → Proposal → Booked → Travelled); per-stage drop-off; export.
**Key actions:** Drill into stage.
**Related screens:** Pipeline.

#### 3.11.7 Pipeline Value
**Primary elements:** Forecast chart; per-stage weighting; export.
**Key actions:** Adjust weighting; export.
**Related screens:** Pipeline.

#### 3.11.8 Export Center
**Purpose:** Generate and download CSV/Excel exports for tax/accounting use.
**Primary elements:** Export type picker; date range; "Generate" CTA; export history list.
**Key actions:** Generate; download.
**Entry points:** Reports Hub; any report "Export".
**Related screens:** Reports Hub.

#### 3.11.9 Lead Sources
**Phase:** P2 (added 2026-10-21 from 3.8.5, BRD §6.5).
**Purpose:** Where leads come from, and how many became clients.
**Primary elements:** The shared period chips; one bar per source (Website form, Email, Phone,
Referral, Social, Other) for leads created in the period, each split into became a client /
still open / closed, with the same figures in a plain table under it. "Already a client"
messages are left out: they were never leads. For website leads, a second small table of
campaign tags (`utm_source`) when any exist.
**Key actions:** Change the period.
**Entry points:** Reports Hub (a tile like the others).
**Related screens:** Leads List (3.8.1), Conversion Funnel (3.11.6, which still starts at
Inquiry: a lead is before the funnel, not a stage of it).
**Rules:** no time-to-first-contact figure (ruled out 2026-10-21). Not in the Export Center.

---

### 3.12 Agent Profile & Settings

> **Ruled 2026-10-17 (grilled with Gyasi, "yes" to every recommendation, Q1 to Q26).** Build
> 3.12.1 to 3.12.4; **3.12.5 Branding waits for P3** (multi-agent). Web first, then an Android
> PR (Profile, Notifications, Availability, and the client "Your advisor" card), then iOS once
> Xcode is installed. Shipped in four PRs: **PR 1** settings page + Profile + Availability (with
> the data and docs), **PR 2** Notifications + Signature + the new alerts + rest hours moving to
> working hours + the out-of-office auto-reply, **PR 3** the client "Your advisor" card,
> **PR 4** Android.
>
> **Where it lives.** One page, `/agent/settings`, with four tabs: Profile, Availability,
> Notifications, Signature (each tab its own URL, `?tab=`). Reached from a new **avatar menu**
> in the agent top bar, which also holds Sign out. Each tab saves on its own; leaving a tab
> with unsaved changes asks first. Every save writes an `audit_event` row with the old and new
> value of each changed field. Only the advisor edits their own settings.
>
> **3.12.1 Profile.** Photo, name, pronouns, email (read-only, with a note on how to change it;
> a proper confirm-the-new-address flow is later), phone, bio, and four social links:
> Instagram, Facebook, LinkedIn, Website. Each link is stored as a full `https://` URL, checked
> on save (a bare `@handle` becomes the full Instagram link); empty ones are hidden from
> clients. **Photo:** JPG, PNG or WebP up to 5 MB, cropped square and shrunk to 400×400 in the
> browser, stored in the public `agent-avatars` bucket (emails need a link that works signed
> out). Removing it falls back to initials on the brand colour. **Clients see it** in a
> "Your advisor" card on the client home and at the top of their conversation: photo, name,
> pronouns, bio, "Usually replies within X hours", social links (PR 3). Today nothing on the
> client side shows any of it.
>
> **3.12.2 Availability.**
> - **Time zone:** an editable list limited to North American zones (USD / North America
>   only). It drives working hours and rest hours.
> - **Working hours:** each day an on/off switch with one From/To range in 30-minute steps.
>   The prototype's hour grid sits above as a read-only picture of the week (no painting).
>   Default Monday to Saturday 7am to 9pm, Sunday off: today's rest hours, inverted.
>   **Working hours ARE the rest hours** (PR 2): push is quiet outside them, then one summary
>   at the start of the next working period. Clients never see the grid.
> - **"Usually replies within":** 2, 4, 12, 24 or 48 hours, default 24. Shown to clients;
>   nothing enforces it.
> - **Out of office:** a block has a start date, an end date (whole days in the advisor's
>   zone) and an optional label. Blocks never overlap; any upcoming block can be edited or
>   deleted; a running one can be ended early ("I'm back"); past blocks drop off the list. While
>   one runs, push is silent and one summary goes at the next working period after it ("…while
>   you were away"), clients see "Away until Jul 7" on their conversation, and an optional
>   **auto-reply** (off by default, text per block) answers the first client message in each
>   thread once per block, as a message from the advisor tagged "Automatic reply", sent through
>   the normal message email, never marking the thread read. No covering advisor (one advisor).
>   Stored in a new `agent_time_off` table (Data-Model §7.5), replacing the untyped
>   `agent_availability.time_off_blocks`.
> - **Calendar sync (Google / Apple): deferred.** OAuth, a stored refresh token and a new-SDK
>   security review make it its own project. The switches are not shown at all.
>
> **3.12.3 Notifications.** Two columns, **Email** and **Push**; no SMS (no provider). Only
> rows that really fire, more added as events get built:
> - **Client message:** push on, email off by default.
> - **New quote request** (a new trigger, an inquiry trip created from a quote request): push
>   on, email on. Locked screen "New trip request from Jordan Hayes"; unlocked adds the
>   destination and dates if given; a tap opens the inquiry trip.
> - **Rest hours:** a link to the Availability tab's working hours (Q6), not a second setting.
>
> The advisor's alert emails go to their sign-in email at once (rest hours quiet push only)
> and carry **no client words**: the client's name, the trip and an "Open in Story-Tail" link,
> so client words (and any card number a client types) stay out of the advisor's mail provider.
> The summary after rest hours or time off: one push at the start of the next working period,
> "3 clients wrote while you rested" or "…while you were away", nothing if nothing is unread.
>
> **3.12.4 Signature.** Plain text (no rich text: stored HTML in email is an injection risk),
> up to 8 lines and 500 characters, with three merge fields `{{agent.name}}`,
> `{{agent.phone}}`, `{{agent.email}}`; typed links become clickable in the email. A live
> preview beside it, as A3124. Default: the prototype's text without the locked line. It goes
> on **client message emails only** (auth mail is system mail), under the advisor's words and
> above "Open the conversation". A locked line, **"Story-Tail Adventures · Hosted by
> Inteletravel"**, always prints under it and cannot be edited.
>
> **Built (PR 1, merged as #144, and PR 2).** Choices made in the build, within the rulings:
>
> - **The photo is stored as a path** in the public bucket, never an absolute URL (inside a
>   function's container the Supabase origin is `http://kong:8000` locally); each surface adds
>   its own public origin.
> - **Rest hours (PR 2):** `agent_rest_until()` decides for advisors from working hours and time
>   away; clients' email rest hours are unchanged. An advisor with no working day at all is never
>   held (a notification that could never go). Held notifications are re-timed when hours, time
>   zone or time away change. The summary says "while you were away" when time away was the
>   reason, and counts trip requests apart from messages ("2 new messages and 1 trip request…").
> - **Trip-request push** went to browsers only until PR 4; Android shows it since then, and only
>   iOS (not built) is skipped for it (not failed).
> - **The quote-request alert is raised by `quote-request` itself**, not a trigger on `trip`: the
>   advisor's own "New trip" also starts at `inquiry` and must not alert.
> - **The auto-reply** is a real message from the advisor (`message.is_auto_reply`), tagged
>   "Automatic reply" on both sides, emailed to the client the usual way with the signature. It
>   never marks the thread read and never stops the reply-owed clock. Its default words wait in
>   the dialog even while it is off. A running block's reply cannot be edited (only ended early).
> - **The auto-reply's default words** came out of the brand-voice review as "...Your plans are
>   in good hands." (not "Your trip": a new inquiry has no trip yet).
> - **PR 3, the client's "Your advisor" card** reads `client_advisor_card()`: only the
>   client-facing fields (no email, phone, hours or time-away label). The dashboard card shows
>   photo, name, pronouns, the reply-time promise, a 3-line bio and the links; the conversation
>   headers and the new-message form show the photo and the promise. While a block runs every
>   one says "Away until Tuesday, October 20" (the first day back). 24 and 48 hours read as "a
>   day" and "2 days". A failed read keeps the old fixed words rather than an empty card.
> - **Signature:** saving the default's exact text stores nothing, so a better default later
>   still reaches an advisor who never wrote their own. Bare domains become links only with a
>   common web ending, so "St.Lucia" stays text. The plain-text email puts it after the standard
>   `-- ` separator.
>
> **Built (PR 4, Android, 2026-10-17).** Choices made in the build, within the rulings:
>
> - **More is the phone's home for settings** (§6.6's fourth tab, now built): the advisor's card
>   (photo, name, "Away now" while time away runs), then Profile, Availability and Notifications,
>   then **Sign out**, which left every tab's top bar as §6.6's amendment said it would.
>   **Signature** is a disabled row saying it changes on the web (Q10), not a hidden one.
> - **No phone artboard exists** for §3.12, so the screens follow the web tabs' fields and words
>   in the phone's settings-list grammar. Left off as narrower than the web: the profile's "How
>   you appear" preview and the read-only week picture.
> - **The same doors as the web:** `agent_settings_self()` to read, the `agent-settings` ops to
>   write, each screen saving on its own and asking before leaving unsaved changes. The phone
>   checks only what it can say before a round trip (name, phone, dates, the auto-reply's field);
>   social links go to the function, whose sentence is shown as written.
> - **Photo:** the system photo picker (no storage permission), centre-cropped to 400×400 JPEG on
>   the phone and sent as base64, as the browser does. No image library was added: the public
>   photo is fetched with the HTTP client the app already has and drawn with Compose's decoder.
> - **Trip-request push:** the FCM message carries the trip id only; the phone reads the client's
>   name, destination and dates over its own session (one accessor, `agent_trip_overview`). The
>   locked screen says "New trip request from Jordan Hayes"; a tap opens the inquiry trip. Its own
>   Android channel ("Trip requests"), so the phone's settings can quiet it apart from messages.
> - **"Automatic reply"** shows under the advisor's out-of-office reply in both phone threads.
> - **The client's "Your advisor" card** on the phone reads PR 3's `client_advisor_card()`: the
>   home card (photo, name, pronouns, promise or "Away until", three lines of bio, links), both
>   conversation headers and the new-message screen, keeping the fixed words when the read fails.

#### 3.12.1 Agent Profile / My Account
**Purpose:** Manage personal information, photo, contact channels.
**Primary elements:** Profile photo upload; name; email; phone; bio (used in client communications); social links.
**Key actions:** Edit; save.
**Entry points:** Profile menu.
**Related screens:** Email Signature, Notification Preferences (Agent), Security.

#### 3.12.2 Agent Calendar / Availability
**Purpose:** Set working hours and out-of-office.
**Primary elements:** Weekly availability grid; out-of-office block scheduler; calendar sync (Google/Apple).
**Key actions:** Edit availability; schedule OOO.
**Entry points:** Profile menu; Calendar.
**Related screens:** Calendar View.

#### 3.12.3 Agent Notification Preferences
**Purpose:** Control alerts the agent receives.
**Primary elements:** Channel matrix (email, push, SMS) by category (Lead, Message, Status Change, Payment Activity, Commission Received).
**Key actions:** Toggle; save.
**Entry points:** Profile menu.
**Related screens:** Profile.

> **Amended 2026-10-21 (BRD §6.5).** A lead's message alerts the advisor through the same switch
> as a quote request, and the row is renamed from "New trip request" to **"New inquiries and
> messages"** (hint: "A client asks for a quote, or someone without an account writes to
> you."). The stored key stays `quote_requests`, so saved settings carry over. The alert says
> who and links to the lead (3.8.2), never what they wrote; on the phone, until the Android PR
> lands, tapping it opens the worklist.

#### 3.12.4 Email Signature Configuration
**Purpose:** Standard signature for all outbound email.
**Primary elements:** Rich-text editor with merge fields; live preview.
**Key actions:** Save.
**Entry points:** Profile menu.
**Related screens:** Template Editor.

#### 3.12.5 Branding Settings (Multi-Agent Future)
**Purpose:** When multiple agents work under Story-Tail Adventures, allow per-agent overrides while preserving the master brand.
**Primary elements:** Logo override; signature overrides; restricted to elements that don't conflict with the master brand guide.
**Key actions:** Save.
**Entry points:** Profile menu (when applicable).
**Related screens:** Profile.

---

## 4. Responsive Design — Mobile, Tablet, Web

Every screen in this inventory ships in three responsive variants: **mobile**, **tablet**, and **web (desktop)**. This section defines the breakpoints, universal principles, and named reusable patterns that the variants follow, plus a per-screen mapping showing which pattern each screen uses and any meaningful deviations.

This approach (define reusable patterns once, map screens to patterns) is intentional. Triplicating every screen description for three viewports would balloon the document and obscure what actually differs between variants. Designers and engineers should read Section 4.3 to internalize the patterns, then use Section 4.4 to look up the specific behavior for any screen.

### 4.1 Breakpoints

| Variant | Width | Target Devices | Primary Interaction |
|---|---|---|---|
| Mobile | < 768px | iPhone, Android phones | Touch, portrait dominant, thumb reach |
| Tablet | 768px – 1199px | iPad, Android tablets, small laptops | Touch + occasional mouse, both orientations |
| Web (Desktop) | ≥ 1200px | Desktop browsers, large laptops | Mouse + keyboard, hover states, multi-pane |

In Compose Multiplatform terms these map to `WindowWidthSizeClass.Compact`, `Medium`, and `Expanded` respectively, which makes the implementation contract straightforward across the KMP shared module.

### 4.2 Universal Principles

These apply to every screen regardless of viewport:

**Brand fidelity is constant.** Colors, typography, logo placement, and tone do not change between viewports. Visual hierarchy may shift but the brand should feel like one product across all three.

**Touch-first targets on mobile and tablet.** All interactive elements meet a minimum 44×44pt target on touch viewports. Web can use smaller targets where mouse precision is assumed but should match touch sizing for primary CTAs.

**Content parity, not feature parity.** Mobile and web should show the same *information* about any given object, but mobile may surface less *at once* through progressive disclosure (sheets, sections, drawers). The user must never be told "this feature requires a desktop" unless the activity is genuinely desk-bound (e.g., bulk template editing, advanced reporting — explicitly web-only at MVP per Section 4.5).

**Navigation morphs, doesn't disappear.** Bottom tab bar on mobile, hybrid (bottom tabs OR collapsible side nav depending on orientation) on tablet, persistent left rail on web. Top utility bar (search, quick-add, notifications, profile) is present on all viewports.

**Forms wrap, never overflow.** All form layouts collapse to single column on mobile, two-column where it helps on tablet, and use multi-column or side-by-side labels on web. No horizontal scrolling on data tables — they reformat into stacked cards on mobile and tablet, and only show as true tables on web.

**Tablets get the most design attention.** Tablet is the variant most likely to be under-designed because it falls between two more obvious targets. Treat tablet as a first-class design problem: do not let it be "the mobile layout stretched out" or "the web layout shrunk down."

**Keyboard and hover on web.** Web variants get hover states, keyboard shortcuts (where helpful: `/` for search, `n` for new, `?` for help map), right-click context menus on data rows, and drag-and-drop affordances. None of those exist on mobile or tablet.

**Offline-aware on mobile.** Only the mobile variant aggressively caches content for offline use. Tablet variants of the native iOS and Android apps inherit the same offline cache; the web app (any viewport) is always online by assumption — there is no PWA installation flow at MVP.

### 4.3 Reusable Responsive Patterns

The following named patterns cover the responsive behavior of the vast majority of screens. Section 4.4 maps each screen to a pattern and notes any deviations.

#### Pattern A — Auth / Simple Form
Used for login, registration, MFA, password reset, single-purpose forms.

- **Mobile.** Single full-width column, full-screen layout, branded header at top, primary CTA fixed near the keyboard, social-login buttons stacked vertically, large 56pt tap targets, keyboard-aware scroll, password manager autofill optimized.
- **Tablet.** Centered card (~480pt wide) on a branded background, social-login buttons side-by-side, more vertical breathing room, both portrait and landscape supported.
- **Web.** Two-column split (~50/50): brand illustration or rotating hero on the left, form panel (~400pt wide) on the right. Persistent links to legal pages in footer. Enter key submits.

#### Pattern B — List / Index
Used for trip lists, client rosters, message inboxes, lead inboxes, commission lists.

- **Mobile.** Vertical list of cards (one item per row); each card is touch-optimized with primary info, secondary info, and one quick action; pull-to-refresh; filter and search collapsed behind icon buttons; "Sort" opens a bottom sheet.
- **Tablet.** Either a two-column card grid (portrait) or a master-detail split (landscape) where tapping a row opens a detail pane on the right without leaving the list. Filters expanded into a top bar.
- **Web.** True data table with sortable column headers, sticky header row, row-hover highlights, right-click context menu, keyboard navigation (arrow keys, Enter to open), bulk-select checkboxes, persistent filter sidebar where the list has many filter dimensions.

#### Pattern C — Detail / Master-Detail
Used for Trip Detail, Client Detail, Lead Detail, Commission Detail.

- **Mobile.** Full-screen detail; back button to list; tabs as a horizontal scrollable strip near the top; sub-sections collapsible accordions.
- **Tablet.** In landscape, master-detail with list on left (1/3) and detail on right (2/3). In portrait, full-screen detail with breadcrumb back. Tabs as visible horizontal strip, all visible at once.
- **Web.** Detail page with persistent left navigation; tabs as horizontal buttons; secondary information in a right rail (e.g., agent contact card, recent activity); keyboard shortcuts to switch tabs.

#### Pattern D — Dashboard
Used for Client Dashboard, Agent Worklist, Commission Dashboard, Reports Hub.

- **Mobile.** Vertically stacked sections; KPI cards in a horizontal carousel near the top; each section has a "See all" link rather than showing exhaustive data; charts simplified to sparklines.
- **Tablet.** Two-column grid where KPI strip spans full width at top and sections fill below; charts richer than mobile but compact.
- **Web.** Three- or four-column grid; KPI strip with full charts inline; configurable widget layout for the agent dashboard; charts use full visualization capabilities.

#### Pattern E — Editor / Builder
Used for Trip Builder Workspace, Itinerary Editor, Proposal Builder, Template Editor, Email Signature Editor.

- **Mobile.** Single-pane editing; the workspace fills the screen; "Add component", side panels, and pickers all open as full-height bottom sheets; auto-save aggressive; preview is a separate full-screen mode the user toggles into.
- **Tablet.** Split view in landscape: workspace on the left (~60%) and a contextual panel on the right (~40%) for component types, properties, or live preview. Portrait collapses to mobile-style with a side panel toggle button.
- **Web.** Three-pane layout: left rail for asset library (templates, saved components), center workspace, right rail for properties of the selected element or live preview. Drag-and-drop between panes. Multi-select and keyboard nudging supported.

#### Pattern F — Search & Results
Used for Search Form, all Search Results screens, Public Search variants.

- **Mobile.** Search form is a full-screen sheet; results are a vertical list of large cards (one per row); filters open as a bottom sheet; map view is full-screen toggle, not side-by-side.
- **Tablet.** Search form is persistent at top (collapsible); results in a two-column grid; map/list toggle reveals a map on right (1/2) in landscape; filters in a collapsible side drawer.
- **Web.** Persistent left filter rail; results in a three- or four-column grid; map view occupies right half with synchronized hover (hover a card → highlight on map); pagination or infinite scroll with sticky filter context.

#### Pattern G — Wizard / Multi-Step
Used for Onboarding (client and agent), Create New Trip flow, Convert Lead to Trip, Quote Request Form.

- **Mobile.** One step per screen, full-screen; progress indicator at top; "Back" and "Next" CTAs persistent at bottom; ability to save progress and resume later.
- **Tablet.** Same one-step-per-screen approach but with more breathing room; progress indicator shows all steps with current highlighted; preview/summary panel visible on the right where applicable.
- **Web.** All steps visible as a left-rail stepper; current step occupies the main area; summary panel on the right; user can jump back to completed steps; keyboard navigation between steps.

#### Pattern H — Marketing / Public Page
Used for App Subdomain Public Landing, About / How It Works, Footer Pages.

- **Mobile.** Single column, hero image scales full-width, content sections stacked, CTAs full-width, testimonial carousel swipeable, sticky bottom CTA for primary action.
- **Tablet.** Hero with two-column layout where appropriate (image + text); content sections may use two-column grids; CTAs centered.
- **Web.** Full marketing layouts with multi-column sections, parallax-light hero, side-by-side image/text blocks, testimonial grids; SEO-optimized server-rendered (Kotlin/JS + React per BRD recommendation).

#### Pattern I — Reading / Content
Used for Itinerary Viewer, Itinerary Day Detail, Past Trip Memory View, About / How It Works.

- **Mobile.** Single column reading width, generous line height, large readable type (17pt body); day navigator as a horizontal scrollable chip strip; activities as full-width cards with images.
- **Tablet.** Reading width capped (~640pt) with margins; day navigator visible as a sidebar in landscape, chip strip in portrait; activities as cards with images aligned left.
- **Web.** Two-column layout: day navigator and trip overview on left (sticky), content on right with reading width capped (~720pt) for legibility; "Download PDF" and "Share" CTAs in a sticky header.

#### Pattern J — Modal / Sheet / Confirmation
Used for confirmations (cancel trip, merge clients), gates (sign-up prompt), pickers (template picker), short forms (mark paid), and other interrupts. *(Amended 2026-10-16: "revoke card" and "reveals (card PAN)" are gone with §2.4 and the old 3.6.4; the app holds no card.)*

- **Mobile.** Full-screen modal or full-height bottom sheet; "Cancel" in top-left, primary action in top-right or as a persistent bottom button; swipe-down to dismiss for non-destructive sheets.
- **Tablet.** Centered modal (~600pt wide) over a dimmed background; for picker-style modals, may use a wider layout with preview.
- **Web.** Centered modal (~480–720pt depending on content) with explicit close button and "Cancel" / primary action buttons in the lower-right; Escape key dismisses; focus trapped while modal is open.

### 4.4 Per-Screen Variant Mapping

Each screen's pattern assignment and any meaningful deviations from the pattern. Where a deviation is not noted, the screen follows the named pattern's defaults exactly.

#### Client — Public / Pre-Auth (2.0.x)
- **2.0.1 App Subdomain Public Landing** — Pattern H, with one deliberate deviation: **no mobile sticky bottom bar.** The September 2026 mobile artboard (`M201_PublicLanding`, the one Pattern H artboard that passes no `footer` to `MFrame`) anchors "Create an account" / "Sign in" / "Take a quick tour" full-width at the foot of the hero, above the fold and above the scripture strip. The page only scrolls ~210px on a 812px viewport, so a fixed bar would spend 77px permanently duplicating a button that never scrolls out of view. Tablet adds "Take a tour" as secondary; web shows full hero with rotating destination imagery. *(Recorded 2026-09-06 — this bullet previously read "Mobile sticky CTA is 'Sign in'", which the build has never matched. Every other Pattern H screen in §2.0 does render the bar.)*
- **2.0.2 About / How It Works** — Pattern I. FAQ section uses accordion on mobile/tablet, two-column on web.
- **2.0.3 Public Search Landing** — Pattern F (entry variant). Mobile shows the "sign in to save" banner as a sticky bottom strip; tablet/web shows it as a top banner with dismiss.
- **2.0.4 Public Search Results** — Pattern F. Save/quote CTAs trigger Sign-up Gate (Pattern J) on all viewports.
- **2.0.5 Public Property/Cruise/Tour Detail** — Pattern C. "Message Gyasi without an account" is a sticky bottom button on mobile, a side rail CTA on tablet/web.
- **2.0.6 Sign-up Gate** — Pattern J. Mobile uses full-height bottom sheet; tablet/web a centered modal.
- **2.0.7 Footer Pages** — Pattern I, simplified. Identical content across viewports; mobile uses larger type. Web implementation note: 2.0.2's FAQ ships as a single-column accordion on web too (matches the design prototype), and 2.0.6 ships as a route rather than a modal.
- **2.0.8 Caribbean / 2.0.9 Cruises / 2.0.10 Honeymoons** — Pattern H. Web: inquire bar sticks under the top bar, 3-column trip grid, island tiles in one row. Tablet: 2-column grid; the four-cell inquire bars (2.0.8, 2.0.10) wrap to two rows of two, while the three-cell Cruises bar fits one row. Mobile: single column, island tiles as a horizontal snap strip, trips as image-left rows, inquire bar replaced by the sticky bottom CTA ("Request a quote").
- **2.0.11 About Gyasi** — Pattern H with Pattern I reading widths. Web: two-column hero (copy + portrait), 4-up stats strip, two-column story/credentials, 3-column testimonials. Tablet: hero keeps two columns, story stacks above credentials. Mobile: stacked; portrait becomes a round badge on the hero; testimonials as a horizontal snap strip; sticky bottom CTA.
- **2.0.12 Message Gyasi** — Pattern J (centered card, like 2.0.6's `/join`). Web, tablet and phone alike; on Android it is a screen in the public flow.

#### Client — Authentication & Onboarding (2.1.x)
- **2.1.1 Login** — Pattern A.
- **2.1.2 Registration** — Pattern A. Web shows password strength meter inline; mobile shows it below field.
- **2.1.3 Email Verification** — Pattern A, simplified — single message + CTA.
- **2.1.4 Forgot Password** — Pattern A.
- **2.1.5 Reset Password** — Pattern A.
- **2.1.6 MFA Setup** — Pattern A. QR code is large and centered on tablet/web; mobile shows it sized for the device screen.
- **2.1.7 MFA Challenge** — Pattern A. Code input uses native numeric keyboard on mobile.
- **2.1.8 Social Login / Linking** — Pattern J (modal-like).
- **2.1.9 Welcome / First Login** — Pattern G. Mobile is full-screen carousel; tablet/web shows multiple cards at once.
- **2.1.10 Profile Completion** — Pattern G.
- **2.1.11 Travel Preferences Capture** — Pattern G. Tag pickers WRAP on every width rather than scrolling horizontally on mobile (resolved September 2026): the screen's instruction is "tag what's true", and a scroller hides the options that instruction depends on people seeing. Each chip is a real `<input type="checkbox">` — a `<span>` is not focusable, not announced and not operable by keyboard.
- **2.1.12 Travel Companions / Household** — Pattern G.
- **2.1.13 Connect with Agent / Invite Code** — Pattern A.
- **2.1.14 Onboarding Complete** — Pattern G (final step). Recommended-actions cards stack on mobile, 2x2 grid on tablet, horizontal row on web.

#### Client — Dashboard & Trip Experience (2.2.x)
- **2.2.1 Client Dashboard / Home** — Pattern D. Mobile hero countdown is full-width; tablet/web shows it alongside a "today's weather" widget. **The weather widget was NOT built** (September 2026): `itinerary_day.weather_forecast` is agent-authored and cached per ITINERARY DAY, so there is no reading for "today" on a dashboard whose trip may be months away, and no weather integration exists to supply one (BRD §9 names none). The hero is full-width at every size instead; the forecast appears where it has data, on 2.2.4 and 2.2.5.
- **2.2.2 All Trips List** — Pattern B, with one recorded deviation: **a card list at every width, not a data table on web.** Pattern B's web column ("true data table with sortable headers, right-click menu, bulk-select") is written for the agent surface, where a hundred rows need scanning; §4.3 sizes a traveler's account at a handful of trips, and each one is a photograph they recognise before they read the title — the artboard draws image-led cards at 1280px for that reason. Search and sort are absent rather than inert for the same reason: a search field over four rows is furniture. **Built September 2026 as described here.**
- **2.2.3 Trip Detail / Overview** — Pattern C.
- **2.2.4 Itinerary Viewer** — Pattern I.
- **2.2.5 Itinerary Day Detail** — Pattern I. Maps are full-screen on mobile, inline on tablet/web.
- **2.2.6 Trip Document Library** — Pattern B. Documents shown as thumbnails (grid) on tablet/web, list on mobile.
- **2.2.7 Trip Messages / Thread** — Pattern J-adjacent (chat-style). Mobile is full-screen; tablet/web shows inline within Trip Detail's side rail.
- **2.2.8 Empty Trip Component States** — Inline within Itinerary Viewer; identical content across viewports.
- **2.2.9 Trip Status Change Notification View** — Pattern J. Mobile sheet; tablet/web modal.
- **2.2.10 Trip Cancellation View** — Pattern C variant.
- **2.2.11 Past Trip Memory View** — Pattern I + photo gallery. Photo grid is 1-col on mobile, 3-col on tablet, 4-col on web.

#### Client — Self-Guided Search (2.3.x)
- **2.3.1 Search Landing / Inspiration Hub** — Pattern F (entry variant). Mobile: single column with hero search. Tablet: hero + 2-col inspiration grid. Web: hero + 3-4 col grid with filter sidebar collapsed.
- **2.3.2 Search Form** — Pattern F.
- **2.3.3 Search Results — Hotels** — Pattern F.
- **2.3.4 Search Results — Cruises** — Pattern F.
- **2.3.5 Search Results — Flights** — Pattern F.
- **2.3.6 Search Results — Tours** — Pattern F.
- **2.3.7 Property / Cruise / Tour Detail** — Pattern C. Image gallery is swipeable on mobile, lightbox on tablet/web.
- **2.3.8 Quote Request Form** — Pattern G.
- **2.3.9 Quote Request Confirmation** — Pattern J.
- **2.3.10 Saved Searches & Favorites** — Pattern B.

#### Client — Payment & Card Authorization (2.4.x) (Retired 2026-10-16)
> **Amended 2026-10-16.** All seven screens are retired (§2.4); the mapping below is kept as a
> record only. The client's pay button and "I've paid" live inside 2.2.3's payment timeline
> and follow its Pattern C.

- **2.4.1 My Cards / Payment Methods List** — Pattern B. Cards displayed as visual card-shaped tiles on all viewports (this is one of the rare places where mobile actually shows richer visual treatment because of the credit-card metaphor).
- **2.4.2 Add Card** — Pattern A. Stripe Elements responsive natively; on mobile uses native payment-keyboard.
- **2.4.3 Card Authorization for Trip** — Pattern A + Pattern J (consent step).
- **2.4.4 Card Authorization Confirmation** — Pattern J.
- **2.4.5 Card Use History / Activity** — Pattern B.
- **2.4.6 Card Use Detail / Event Detail** — Pattern C variant (single-page detail).
- **2.4.7 Revoke Card Authorization Confirmation** — Pattern J. Always a modal/sheet because this is consequential.

#### Client — Account & Profile (2.5.x)
- **2.5.1 Account Overview** — Pattern D variant. Mobile: list of tiles. Tablet/web: grid of tiles.
- **2.5.2 Personal Info Edit** — Pattern A.
- **2.5.3 Travel Preferences Edit** — Pattern A. Same chip behavior as 2.1.11.
- **2.5.4 Travel Documents** — Pattern B. A type badge and filename per row, not a thumbnail grid: previews would sign every document on every page load and write an access record for each. See the note at 2.5.4.
- **2.5.5 Document Upload / Camera Capture** — Pattern J. Mobile uses native camera; tablet uses either camera or file picker; web is file picker only.
- **2.5.6 Notification Preferences** — Pattern A (matrix form). Mobile: stacked toggles per category. Tablet/web: actual matrix table. Two channel columns, not three — SMS was removed 2026-09-10; see the note at 2.5.6.
- **2.5.7 Security Settings** — Pattern A.
- **2.5.8 Connected Accounts** — Pattern A.
- **2.5.9 Privacy & Data Export** — Pattern A.
- **2.5.10 Account Closure** — Pattern J (destructive confirmation).
- **2.5.11 Help & Support** — Pattern I + Pattern B (FAQ list).

#### Client — Messaging (2.6.x)
- **2.6.1 Messages Inbox** — Pattern B. Master-detail on tablet landscape and web (inbox left, conversation right).
- **2.6.2 Conversation Thread** — Pattern C (chat-style). Mobile is full-screen; tablet/web inline with inbox.
- **2.6.3 New Conversation** — Pattern A.

#### Client — Mobile-Specific (2.7.x)
- **2.7.1 Offline Itinerary View** — Mobile-only. Adapts Pattern I with offline indicators.
- **2.7.2 Quick Call Advisor** — Mobile-only. Pattern J (full-screen action sheet).
- **2.7.3 Emergency Contacts** — Mobile-only. Pattern J.
- **2.7.4 Push Notification Permission Prompt** — Mobile-only. Pattern J.
- **2.7.5 Biometric Login Setup** — Mobile-only. Pattern A.
- **2.7.6 Calendar Sync** — Mobile-only at MVP (tablet may follow in Phase 2). Pattern A.
- **2.7.7 In-App Settings (Mobile)** — Mobile-only. Pattern A.
- **2.7.8 App Update Required** — Mobile-only. Full-screen blocking modal.

These screens exist only on mobile and tablet PWA installs. The web variant either does not need the feature (e.g., biometric login uses the browser's password manager instead) or provides the capability via a different mechanism documented inline.

#### Client — Group Trip Coordination (2.8.x)
- **2.8.1 Group Trip Overview** — Pattern C.
- **2.8.2 Co-Traveler Invitation** — Pattern A.
- **2.8.3 Group Chat** — Pattern C variant. Same as 2.6.2 but with multiple participants.
- **2.8.4 Co-Traveler View (Limited)** — Pattern I.

#### Agent — Authentication & Activation (3.1.x)
- **3.1.1 Agent Login** — Pattern A.
- **3.1.2 Agent MFA Challenge** — Pattern A.
- **3.1.3 Agent Password Reset** — Pattern A.
- **3.1.4 Agent Invitation / Activation Link** — Pattern A.
- **3.1.5 Account Activation — Set Password** — Pattern A.
- **3.1.6 Mandatory MFA Setup** — Pattern A. QR code centered and large; backup codes printable on web.
- **3.1.7 Agent Profile Setup** — Pattern G.
- **3.1.8 Availability & Calendar Setup** — Pattern G. Web shows true week grid; mobile uses day-by-day stack; tablet hybrid.
- **3.1.9 Email Signature Setup** — Pattern E (editor). Web is primary surface; mobile/tablet support viewing and minor edits.
- **3.1.10 Welcome Tour / First-Run** — Pattern G + coachmarks. Coachmarks adjust to viewport-specific UI positions.

#### Agent — Dashboard & Pipeline (3.2.x)
- **3.2.1 Agent Dashboard / Worklist** — Pattern D.
- **3.2.2 Pipeline / Funnel** — Pattern B variant. **Important deviation:** mobile collapses the kanban into a stage-picker (one stage at a time, swipe between stages). Tablet shows 2-3 stages at once with horizontal scroll. Web shows the full kanban (5 stages side-by-side) with drag-and-drop. *As built (2026-09-23), three parts of this line were substituted deliberately and the §3.2.2 amendment records why: the phone picker is a row of `?stage=` links rather than a swipe, the web columns are flexible rather than five fixed ones, and the stage change is the card menu rather than drag-and-drop. The tablet half shipped as written.*
- **3.2.3 Calendar** — Pattern D variant. Mobile: agenda view default; tablet: week view; web: month view default. *As built (2026-09-23), both defaults are honoured by a CSS breakpoint over one DOM and `?view=` overrides them at any width; the tablet week view is deferred behind §3.12 and tablet gets the month grid. See the §3.2.3 amendment.*

#### Agent — Client Management (3.3.x)
- **3.3.1 Client List / Roster** — Pattern B.
- **3.3.2 Client Detail / Profile** — Pattern C.
- **3.3.3 – 3.3.8 Client tabs (Overview, Trips, Messages, Documents, Notes, Activity)** — Pattern C variants. On mobile each tab is a full screen reached via the tab strip; tablet/web shows all tabs as visible and may show two tabs side-by-side (e.g., Overview + Notes) on web.
- **3.3.9 Create Client** — Pattern A.
- **3.3.10 Edit Client** — Pattern A.
- **3.3.11 Merge Clients** — Pattern J. Web-strongly-preferred — mobile can initiate but the field-by-field picker is desktop-grade and gets a "Best done on desktop" warning on mobile.
- **3.3.12 Archive / Restore Client** — Pattern J.

#### Agent — Trip Builder & Management (3.4.x)
- **3.4.1 Trip List** — Pattern B.
- **3.4.2 Trip Detail (Agent View)** — Pattern C. Both halves are built: a tab strip beside a wide detail pane on web, and on mobile a horizontally scrolling strip where each tab is a full screen. The strip **scrolls and does not wrap** — eight labels will not fit 375pt, and two rows of chips cost the pane below them.
- **3.4.3 Create New Trip — Type Selector** — Pattern G.
- **3.4.4 Trip Builder Workspace** — Pattern E. **Web-primary.** Mobile shows the trip builder as a vertical component list with bottom-sheet add flow — usable for additions and edits, but full trip-building from scratch is awkward. Tablet works comfortably in landscape. Web is the intended deep-work surface.
- **3.4.5 – 3.4.12 Component Add/Edit screens** — Pattern A within Pattern E. Search-based component adds (flight, hotel, cruise, tour) use Pattern F inside the builder.
- **3.4.13 Trip Template Library** — Pattern B + Pattern E. **Web-only at MVP** for editing templates; mobile/tablet can browse and apply.
- **3.4.14 Itinerary Editor** — Pattern E. Web-primary like 3.4.4.
- **3.4.15 Trip Payment Schedule** — Pattern A.
- **3.4.16 Cancel / Archive Trip** — Pattern J.

#### Agent — Proposal & Itinerary (3.5.x)
- **3.5.1 Proposal Builder** — Pattern E. Web-primary.
- **3.5.2 Proposal Preview** — Pattern I.
- **3.5.3 Send Proposal** — Pattern A.
- **3.5.4 Proposal Sent Confirmation** — Pattern J.
- **3.5.5 Itinerary Auto-Generator** — Pattern E. Web-primary; mobile/tablet support previewing the generated output.
- **3.5.6 Itinerary Preview (Agent)** — Pattern I.
- **3.5.7 Publish Itinerary Update** — Pattern J.

#### Agent — Supplier Payments (3.6.x)
> **Amended 2026-10-16.** Reshaped per §3.6. **Web only, no phone treatment**, like §3.7.
- **3.6.1 Trip Payments** — Pattern B (a row per milestone, inside Trip Detail's Payments tab).
- **3.6.2 Send Payment Link** — Pattern J (the template picker over the trip's thread, §3.10.3).
- **3.6.3 Authorization Request Sent** — Removed 2026-10-16.
- **3.6.4 Reveal Card Number** — Removed 2026-10-16. The app holds no card.
- **3.6.5 Mark Paid** — Pattern J (a short form in a dialog).
- **3.6.6 Payment History** — Pattern B.
- **3.6.7 Set or Update Spending Limit** — Removed 2026-10-16.

#### Agent — Commission Tracking (3.7.x)
- **3.7.1 Commission Dashboard** — Pattern D.
- **3.7.2 Commission List** — Pattern B.
- **3.7.3 Commission Detail / Edit** — Pattern C.
- **3.7.4 Add Commission Entry** — Pattern A.
- **3.7.5 Inteletravel CSV Import** — Pattern G. **Web-only at MVP** — CSV mapping is desk work; mobile shows a "Best done on desktop" message with link to email-yourself-the-CSV.
- **3.7.6 Reconciliation View** — Pattern B variant (side-by-side match). **Web-primary**; tablet supports landscape; mobile is read-only.
- **3.7.7 Commission Forecast / Pipeline** — Pattern D.

#### Agent — Leads (3.8.x)
- **3.8.1 Leads List** — Pattern B. **Web and tablet only** (2026-10-21); the phone has no Leads screen.
- **3.8.2 Lead Detail** — Pattern C.
- **3.8.3 Invite to an Account** — Pattern J (dialog; was Convert Lead to Trip, Pattern G).
- **3.8.4 Close / Delete as Spam** — Pattern J.
- **3.8.5 Add Lead** — Pattern A (was Lead Source Analytics, now 3.11.9).

#### Agent — Login Support (3.9.x)
- **3.9.1 Client Account Management Screen** — Pattern C variant (per-client admin).
- **3.9.2 – 3.9.5 Reset / Magic Link / Verify Email / Lock-Unlock** — Pattern J (confirmation modals).
- **3.9.6 Client Login Activity** — Pattern B.
- **3.9.7 Merge Duplicate Accounts** — Same as 3.3.11.

#### Agent — Messaging & Templates (3.10.x)
- **3.10.1 Agent Inbox** — Pattern B. Master-detail on tablet/web.
- **3.10.2 Conversation Thread (Agent)** — Pattern C (chat-style).
- **3.10.3 Template Picker** — Pattern J.
- **3.10.4 Template Library** — Pattern B. **Web-primary** for editing.
- **3.10.5 Template Editor** — Pattern E. **Web-only at MVP.**
- **3.10.6 Bulk Send (Future)** — Pattern G. **Web-only.**

#### Agent — Reporting (3.11.x)
- **3.11.1 Reports Hub** — Pattern D variant (tile grid).
- **3.11.2 – 3.11.7 Individual Reports** — Pattern D variants. **Web-primary** for all reports; mobile shows summary KPIs; tablet supports basic interaction.
- **3.11.8 Export Center** — Pattern A. **Web-only** for downloads.
- **3.11.9 Lead Sources** — Pattern D. Web only, like the rest of §3.11.

#### Agent — Agent Profile & Settings (3.12.x)
- **3.12.1 Agent Profile / My Account** — Pattern A.
- **3.12.2 Agent Calendar / Availability** — Pattern G variant. Week grid is web-primary.
- **3.12.3 Agent Notification Preferences** — Pattern A.
- **3.12.4 Email Signature Configuration** — Pattern E. **Web-primary.**
- **3.12.5 Branding Settings** — Pattern A. Web-only at MVP.

### 4.5 Web-Only and Mobile-Only Screens (Summary)

This table consolidates screens that are intentionally not built for all three viewports at MVP. Phase 2+ may expand coverage; the BRD's "agent on mobile is for triage only" stance drives most of these decisions.

| Screen | Available on Mobile | Available on Tablet | Available on Web |
|---|---|---|---|
| Trip Template Library (3.4.13 — edit) | View only | View only | Full |
| Itinerary Auto-Generator (3.5.5) | Preview only | Full | Full |
| Inteletravel CSV Import (3.7.5) | Redirect | Full | Full |
| Reconciliation View (3.7.6) | Read-only | Full | Full |
| Template Editor (3.10.5) | View only | View only | Full |
| Bulk Send (3.10.6) | Not available | Not available | Full |
| Reports — detail views (3.11.x) | Summary only | Basic | Full |
| Export Center (3.11.8) | Initiate only | Initiate only | Full |
| Branding Settings (3.12.5) | Not available | Not available | Full |
| Offline Itinerary (2.7.1) — Phase 3 | Full (Android tablet app) | Full (Android tablet app) | Not applicable |
| Quick Call Advisor (2.7.2) | Full | Tap-to-call where supported | Not applicable |
| Emergency Contacts (2.7.3) | Full | Full | Not applicable |
| Biometric Login (2.7.5) | Full | Full (where supported) | Not applicable (password manager) |
| App Update Required (2.7.8) | Full | Full | Not applicable |

### 4.6 Implementation Notes for Kotlin Multiplatform

Three notes specific to the KMP stack chosen in the BRD:

**One shared layout token system, three render targets.** Define spacing, type, and breakpoint tokens in the shared module so Compose Multiplatform (mobile), Compose Multiplatform for Web or Kotlin/JS + React (web), and tablet variants all reference the same source of truth.

**Window size class drives variant selection.** Use Compose Material's `WindowSizeClass` (Compact / Medium / Expanded) as the single switch that drives Pattern selection, rather than hard-coded pixel checks scattered through component code. This makes the breakpoints in Section 4.1 a single configuration point.

**Web SEO needs server rendering for public screens.** All Pattern H screens (public landing, about, footer pages, public search) must render server-side for SEO. The BRD's recommendation is to use Kotlin/JS + React (or even Next.js with calls to the Ktor backend) for these surfaces while using Compose Multiplatform for Web for the authenticated portal. The patterns in this section apply equally to both — only the rendering technology differs.

---

## 5. Cross-Cutting Screen States

Every screen in this inventory must consider four states beyond the "happy path":

**Loading state.** Skeleton placeholders that match the screen's layout; brand-aligned progress indicators; avoid spinner-on-blank wherever possible because it hides what is coming.

**Empty state.** A friendly, branded illustration with a one-line explanation of why the screen is empty and a clear CTA to populate it ("No payments scheduled yet. Gyasi will add them here once your trip is booked." / "No trips yet — explore the search to find your next adventure"). *(First example changed 2026-10-16: the old one described a retired §2.4 card screen.)*

**Error state.** Plain-language description of what went wrong; never expose stack traces; retry CTA where applicable; "Message Gyasi" CTA as a fallback escalation path. Inline error color is `md.error` — see Design-System §4.1, which is authoritative for it.

> Colour note, resolved September 2026. This section used to say "Tropical Orange (#E85D2A) for inline error highlights, never red (Storybook Red #8B2020)". Both hexes predate the current palette — the orange token is #E87722 and there is no #8B2020 — so the sentence was describing a palette the system no longer has. Screens 2.1.1–2.1.8 shipped with `md.error`, orange is the brand accent used for overlines and emphasis, and using one colour for both would remove the distinction. The Design System owns error colour; this section no longer contradicts it.

**Permissions / unauthorized state.** When a client tries to access an agent screen, or vice versa, present a clear "You don't have access to this view" with the appropriate redirect.

In addition to those four, three more states apply selectively:

**Offline state (mobile).** Cached content where available; "Offline — last synced X minutes ago" banner; queued-action indicator for things that will sync when reconnected.

**Stale data state.** When the platform knows displayed data may be out of date (e.g., a cached travel API result older than its TTL), show a "Refresh" affordance with the last-updated timestamp.

**Maintenance / read-only mode.** Full-screen banner when the platform is in a deploy or maintenance window; degraded features clearly labeled.

---

## 6. Navigation & Information Architecture (Overview)

### 6.1 Client Web Navigation

**Amended September 2026, built as amended.** A 72px vertical **navigation rail** on the left, not a top nav: Trips, Discover, Messages, Wallet, Documents, Account. The logo sits in a 104px top bar above the content alongside a light/dark toggle, notifications and the account avatar — 104px because the bar carries the real brand lockup, whose legibility floor is 80px (Design-System §11.2). The toggle is leftmost in that cluster (Design-System §9.1, added 2026-09-25); it is the only user preference reachable from the shell, because §2.5 Account has no Appearance screen.

This contradicts what this section said originally — "Top nav: Logo, Trips, Search, Messages, Profile menu (with Account submenu)" — and the contradiction was settled in the prototype's favour by Gyasi on 2026-09-06. Three reasons it is the better answer, recorded so nobody re-litigates it:

- **The rail is where the design went.** The Claude Design project draws a rail for the authenticated client surface, and a top nav only for the public one. Building the doc's version would have meant a screen that matches no artboard.
- **Six destinations do not fit a top nav beside a logo** at tablet width without collapsing into a menu, and a menu is where destinations go to be forgotten.
- **It matches the agent surface (§6.4)**, so one shell serves both roles as §3.x lands.

Note the destinations are NOT the same set as §6.3's bottom bar, and this is deliberate rather than an inconsistency — see the note there. "Search" is renamed **Discover** on both surfaces: it is a curated catalog at Phase 1, and "Search" promises a query box that does not exist until the Phase 2 API integration.

> **Amended 2026-10-16 — Wallet leaves the rail.** Wallet was §2.4's home, and §2.4 is retired (the app never holds a card). The rail is now five: Trips, Discover, Messages, Documents, Account. Payments live on each trip's payment timeline (§2.2.3), which is where a client looks for them anyway.

### 6.2 Client Tablet Navigation
The rail from §6.1, unchanged, from 768px up. There is no top-nav-in-landscape / drawer-in-portrait split: the rail is 72px and costs the same in either orientation, and a drawer would have been a third navigation implementation to keep in step with the other two. The bottom tab bar appears below 768px, which is the §4.1 mobile breakpoint.

### 6.3 Client Mobile Navigation

**Amended September 2026, built as amended.** A **four-tab** bottom bar: Trips, Discover, Messages, Account. Originally five (Home, Trips, Search, Messages, Profile) with a floating "Help" button; both changed, per the same 2026-09-06 decision.

- **Home and Trips collapsed into one tab.** The dashboard (2.2.1) *is* the Trips tab root, and the trip list (2.2.2) is one tap inside it. Two tabs for one idea is how a four-tab bar becomes a five-tab bar becomes a menu.
- **Four rather than six.** Wallet (§2.4) and Documents (§2.5.4) stay on the rail and are reached from the trip screens on mobile. *(Amended 2026-10-16: Wallet is gone with §2.4, so the union is five and only Documents is rail-only. The phone's wallet screens and the Account row that opened them are removed.)* A phone bar wants thumb-reachable targets, and §4.2's 44pt minimum across six tabs leaves nothing for a label.
- **No Help FAB.** The prototype's own bottom bar has none, and a floating button that follows the traveler across every screen is the opposite of §2's "leaves room for rest". Help lives in Account.

`web/lib/client/nav.ts` and `domain/trip/ClientDestinations.kt` are the two implementations of this, held in step by `.github/scripts/check_copy_parity.py`. Both model a **union of six destinations with per-surface inclusion flags** rather than one list with a projection, precisely because §6.1's set and this one differ.

### 6.4 Agent Web Navigation
Left rail: Dashboard, Pipeline, Calendar, Clients, Trips, Leads, Messages, Commissions, Reports, Templates, Settings. Top utility bar: light/dark toggle, search, quick-add, notifications, profile menu.

> **Amended September 2026, built as amended.** Three of the five are not what shipped, and the reasons are on `web/components/agent/AgentTopBar.tsx`: search is **absent** rather than disabled (no agent search surface exists, and a field that does nothing is worse than no field), quick-add is drawn **disabled with its reason** (new trip is §3.4.3, new client is §3.3.9), and the profile menu is an initials avatar plus a **sign-out** control — the only one an advisor has on the web, since §3.2 redirects agents off every (client) route including /account.
>
> The **light/dark toggle** was added 2026-09-25 and is leftmost in the cluster, so sign-out stays anchored at the right edge. It is the one control in this bar with something behind it. See Design-System §10.1.
>
> **Amended 2026-09-26 — the rail is SEVEN, and this line's eleven are superseded.** The
> prototype's seven were taken provisionally on 2026-09-19, with `web/lib/agent/nav.ts`
> recording that the final shape would be revisited at §3.3 "once there is more than one
> agent section to use it with". §3.3.1 made Clients the second live destination and Gyasi
> settled it: Worklist · Clients · Trips · Leads · Messages · Commission · Reports.
>
> What the second destination showed that one could not: the rail holds SECTIONS, and §3.2's
> three views share a read model, a date scope and a header — they are three views of one
> section, which is why a view switcher inside it is the honest shape and three rail rows are
> not. Promoting them would have made the rail's first three rows one screen while Clients,
> Trips and Commission were each a whole area. Templates and Settings stay off for the reason
> §6.6 gives about the phone bar: depth is not the same as reach. Settings is reachable from
> the profile menu; Templates is §3.10.4, inside Messaging.
>
> **Amended 2026-10-21: Leads is live.** Until §3.8 was revived (BRD §6.5) the rail drew Leads
> disabled with its reason, the only "deferred" destination. It now opens 3.8.1 like any other.
> The rail stays seven; the phone bar stays four and has no Leads tab (§3.2.1 gives the phone a
> "New leads" count instead).
>
> **Quick-add hides below 640px so the toggle can have its place.** The bar does not overflow — the brand link has no `shrink-0`, so the lockup absorbs the pressure and shrinks past the 80px legibility floor (Design-System §11.2) instead. Measured in Chrome, lockup width against its natural 201px: at 375px it went 152 → 115 when the toggle was added, and back to 144 once quick-add yields; at 400px, 131 → 94 → 120; from 500px up it is 201 either way. A disabled placeholder was costing a working control about 35px of logo at every phone width, so the placeholder gives way.

### 6.5 Agent Tablet Navigation
Collapsible left rail (icon-only by default, expands on hover/tap); top utility bar present. Landscape behaves like a compressed web layout; portrait collapses to a bottom tab bar with the deeper navigation in a drawer.

### 6.6 Agent Mobile Navigation
The mobile experience for agents at MVP is intentionally narrower than web — designed for on-the-go tasks rather than deep work. Bottom tab bar: Worklist, Clients, Messages, More. The full pipeline, reporting, and template management features remain web-only at MVP.

> **Amended 2026-09-23.** The shell also carries a 56dp top bar — screen title left, "Sign out" right — which this line did not anticipate. It adds no destination, so the sentence above still holds as a statement about navigational depth; it exists because Worklist is the whole agent shell in this slice and there is nowhere else to reach sign-out. The §3.2.1 amendment carries the full reasoning, and §3.12 (More) takes the control over when it lands.

> **Amended 2026-09-30, and this one narrows what "narrower" means.** §3.4.2 Trip Detail is now built on the phone with all eight tabs, read-only (Gyasi, asked at approval 2026-09-29). **The bar is still four**, and Trips is still not among them: a trip is reached from the Worklist's rows and from the Clients tab's Trips tab, both of which already carry a `tripId`. So this is a third and fourth level of depth inside two existing destinations rather than a fifth destination, and the sentence above holds as written.
>
> What the sentence does **not** mean, and did not say clearly enough to stop the question being asked: it is not a limit on how much an advisor may read. §3.3.2 established that in practice — its mobile client detail kept every real tab — and §3.4.2 follows it. Narrower is about **writes** (every §3.4 form stays in a browser) and about **navigational depth** (no Trips tab, no Pipeline, no Calendar, no template management, which this line names outright). An advisor standing at a gate needs to read anything about a trip.
>
> Nothing here is "disabled with a reason", which is the web's treatment for an unbuilt control. A read-only screen with no controls says once, in a sentence, where the writes live. Four dimmed buttons on a 375pt screen cost four taps to discover the same thing.

> **Amended 2026-10-15 (§3.10 Stage 3).** Messages is built: three of the four tabs are live,
> and only More (§3.12) is still dimmed. It reads and replies, with internal notes; templates,
> bulk send and bulk archive stay on the web, as this section's first line says of template
> management.

> **Amended 2026-10-17 (§3.12 PR 4).** More is built, so all four tabs are live. It holds the
> advisor's Profile, Availability and Notifications and **Sign out**, which left the top bar as the
> 2026-09-23 amendment promised; the bar keeps the title. Email signature stays on the web.

---

## 7. Open Questions

These are decisions that should be settled before final design and engineering begin.

**Multi-language support.** Many travel clients are bilingual or international. Is Spanish a Phase 1 requirement? It affects how every screen handles text expansion and locale-specific dates/currency.

**Currency display.** ~~USD-first is the default, but suppliers in the Caribbean may quote in EUR or local currency. Should the platform display original currency, convert to USD, or both?~~ **ANSWERED 2026-09-28.** Gyasi: *"I only deal in US Currency I can't operate out of North America. All prices I give will be in USD."* A supplier quoting in euros is converted when the agent enters the cost; the trip's own currency is the one presented to the client, and `trip.currency` is now pinned to `'USD'` by a CHECK constraint (`20260930100000`). §3.2's multi-currency reporting machinery was removed with it — see the amendments under §3.2.1 and §3.3.1. The per-row `currency char(3)` columns stay, because money is stored as cents plus a currency code (CLAUDE.md rule 5) and the cruise catalog genuinely is multi-currency per locale.

**Client app "lite" experience.** Should there be a read-only access mode for invited co-travelers who have not created accounts (e.g., a magic-link itinerary view)? This affects screens 2.8.2 and 2.8.4.

**Agent-on-mobile scope.** ~~How deep should the agent mobile experience go? The current plan limits it to triage tasks; if agents will be building trips on mobile, several additional screens are needed.~~ **PARTLY ANSWERED 2026-09-29.** Gyasi, asked at the §3.4.2 mobile approval: all eight tabs, read-only. So the line is drawn at **reads, not at screens** — an advisor may look at anything about a trip on a phone, and builds nothing there. That settles §3.4.2 and, by the same rule, §3.3.2 retrospectively. What is still open is whether any §3.4 *write* ever wants a phone treatment; the two nearest candidates are the Notes tab (whose write path already exists, so it is one control away) and §3.4.16 Cancel Trip, which an advisor might need on the move and which currently requires a desk. Neither is scheduled.

**Whitelabeling.** If Story-Tail Adventures ever offers the platform to other independent advisors (Phase 4+), some screens will need a "brand owner" parameter throughout. Worth keeping this in mind during initial design even if not implementing.

**Notification screen specificity.** Every push notification could deep-link to a unique screen state. The inventory mentions a few of these but a full notification-to-screen map should be authored alongside this document.

---

*Story-Tail Adventures — Making Travel an Adventure*
