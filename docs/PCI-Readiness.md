# PCI Readiness

Written 2026-12-23 after the December 2026 security audit. This page answers one question:
**if Story-Tail Adventures ever decides to take credit cards, what would it need?**

It does not change any rule. Today the app holds no card data, and bringing cards back needs a
new decision from Gyasi (BRD §10, CLAUDE.md rule 1).

## 1. The short answer

- **Today the app has no card channel.** It never accepts, stores, logs or shows a card number.
  Clients pay suppliers on the supplier's own page through a pay link. By our reading that
  leaves nothing in the app for PCI to assess. That is a reading, not a ruling: the business has
  no merchant account today, so there is nobody to rule on it.
- **Software cannot be "PCI compliant" by itself.** PCI DSS is a standard a *business* validates
  against, to the party it answers to: its acquirer (the bank behind a merchant account) or the
  card brands. The code is one part of that. Policies, vendors, staff devices and scans are the
  rest.
- **Which form applies is not ours to pick.** The PCI Security Standards Council says merchants
  should always confirm what they must validate and report with the party they answer to (its
  2026 bulletin on FAQ 1331). This page is a map, not a ruling.
- **The lightest card path keeps card numbers off our systems entirely.** Each step closer to the
  number adds a great deal of work. Section 3 lists the paths in that order.

## 2. Where the app stands today

### What keeps card data out

| Guard | Where it lives |
|---|---|
| No card tables, fields or SDKs | Data-Model (the card entities were retired 2026-10-16 and their tables dropped) |
| CI refuses a card-shaped number in tracked code, SQL and contract files. It skips `docs/`, `design/`, `.claude/`, `.github/`, lock files, binary files and the generated contract types. | `.github/scripts/scan_pan.py` |
| CI refuses a card column in a migration | `.github/scripts/scan_card_columns.py` |
| CI refuses a card-like field name in Go, Kotlin or the API contract | `.github/scripts/scan_card_fields.py`, `.github/scripts/card_names.py` |
| Free text on a payment milestone cannot hold a card number | Luhn CHECK constraints on `payment_milestone` |
| Card-shaped digits are masked when a message is copied into email or push | `web/internal/domain/carddigits` |
| Pay links are `https://` only, advisor-only, and every change is audited | `web/internal/domain/paylink`, `audit_event` |
| The editor hook warns an agent off writing a card field or number | `.claude/hooks/pan-secret-guard.py` |
| A written check anyone can run | the `audit-pci` skill |

### How far to trust these guards

The December 2026 audit tested each one. In plain terms:

- **The CI scans are the gate.** They run on every pull request. They catch the plain cases
  well: a card number in a standard layout, a card column in a migration, a field with a known
  card word in its name.
- **The CI scans still miss some things.** A field with an unusual name, column names
  written as one comma list, and card-like table names outside a plain SQL `CREATE TABLE` can
  get past the name scan. A person reviewing the change is still the last check.
- **The editor hook is a helper, not a gate.** It only sees edits made through the agent's edit
  tools. It does not see files written from a shell. In the audit's stress test, about one in
  three tries written to dodge it got through. Do not count it as a control.
- **Free text is the weak spot.** A person can type anything into a message. The masking on
  email and push handles card numbers in standard layouts. A number typed in an odd layout can
  still be kept. A change that refuses a message carrying a card number at send time was built
  in this audit and ships on its own. There is no database CHECK on message text, and the other
  free-text boxes do not all apply the same rule yet. One job to make the rule the same in SQL,
  Go and Kotlin is planned.

### What staying card-free depends on

It is a habit, not a one-time fact. It holds only while all of these stay true:

1. No screen, form, API field or database column takes a card number.
2. Nobody pastes a card number into a free-text box and has it kept. Free text (messages, notes)
   is the one way a number could still reach the database, so how the app treats a typed card
   number matters. See Data-Model §18.1a.
3. Logs never record message bodies or payment text.
4. Every backend that can reach the database is in this repo and covered by the checks above.
   A retired backend counts until it is deleted from the host, not only from the repo.

## 3. If cards ever come back: the paths, lightest first

A reminder first. Story-Tail may not charge clients planning or service fees (CLAUDE.md rule 2,
BRD §10.5). So "taking cards" could only ever mean helping a client pay a **supplier**. That
rules out most ordinary checkout designs before PCI is even considered.

| Path | What happens to the card number | Form it most likely means | New work |
|---|---|---|---|
| **0. Pay links (today)** | The client types it on the supplier's page, or on a Travefy invoice. It never touches the app. | None for the app. PCI SSC says a merchant that fully outsources payment, such as by emailing a payment link, is not what its script rule is aimed at (FAQ 1588). | None |
| **1. Redirect to a processor-hosted page** | The client leaves the app and types it on the processor's page. | SAQ A (FAQs 1291, 1292) | A processor contract, its attestation on file, and everything in section 5 marked A |
| **2. Processor iframe inside an app page** | Typed into a frame the processor serves. The app page around it is ours. | SAQ A, plus a confirmation that our page cannot be used to attack the frame. That can be our own script controls, or the processor's written word that its frame, set up as instructed, is protected (the 2025 SAQ A update and FAQ 1588). | Path 1, plus script control and tamper checks on that page |
| **3. Our own form that posts to a processor, or fields built by a processor script** | Typed into a page we serve. | SAQ A-EP (FAQs 1291 to 1293) | Much more: our web server is now in scope |
| **4. A vault that can show the number back to the advisor** | Stored by a vault company. The advisor sees it on screen to type into a supplier portal. | Not a self-serve answer. The advisor's device and the screen that shows the number are in scope. Ask the vault company and the host agency. | Path 2, plus device rules, and a vault fee of about $127 to $1,000 a month (BRD §10) |
| **5. The app stores card numbers itself** | In our database. | Most likely SAQ D. A merchant that keeps card numbers on its own systems cannot use SAQ A (FAQ 1443). | Not a sensible option for a business this size |

Two facts from BRD §10 still stand and limit these paths:
- Stripe never shows a stored card number back, so it cannot support "advisor pays the supplier
  portal with the client's card."
- Only Path 4 does that, and its cost is why the plan changed on 2026-10-16.

## 4. What the app already has that would count

These were read or tested in the December 2026 audit.

- **Advisor sign-in needs a second factor.** The database itself refuses advisor reads and
  writes without it, not only the pages.
- **Every person sees only their own rows.** Row level security on every client table, and all
  advisor reads go through checked database functions.
- **An audit trail, with two known holes.** Pay-link changes and paid marks write an
  `audit_event` row. Not every sensitive change writes one yet, and the rows are not yet
  append-only at the database level (see section 5).
- **Strict browser rules.** No inline scripts or styles, forms can only post to the app, the app
  cannot be framed, and cross-site form posts are refused.
- **Encrypted traffic everywhere,** with HSTS in production.
- **Go libraries are pinned and scanned** on every change (`govulncheck`, Dependabot, exact pins
  with written reviews for the libraries that parse outside input). GitHub Actions are pinned by
  tag today, not by commit.
- **No secrets in the repo,** checked across the full history in this audit. GitHub secret
  scanning and push protection are on.
- **Logs carry no message bodies, tokens or payment text.**
- **One small server and one database,** so the list of systems is short.

## 5. What would be new work

"A" means likely needed even for the lightest card path (Path 1). "B" means likely needed from
Path 2 up.

**Read this table as a working list, not as the standard.** It comes from general knowledge of
PCI DSS, not from the pages listed in section 7. The PCI SSC document site refused automated
reading on 2026-12-22, so no requirement number here was checked. Before any of it is relied on,
read the current PCI DSS and the right SAQ, and confirm each row with the acquirer.

| Need | Today | Level |
|---|---|---|
| A named party to validate to, and the right form confirmed with them | None, because there is no merchant account | A |
| The processor's or vault's current attestation of compliance kept on file, and a written list of who is responsible for what | None | A |
| Written policies: security, incident response, vendor management, who has access | None written | A |
| Sign-in rules for anyone who can reach card screens: short idle timeout, lockout after repeated bad passwords, second factor for every such person | Advisor second factor yes. Idle timeout and lockout are not set. | A |
| An approval step before code reaches production, and a record of it | One person, one green CI run | A |
| Outside vulnerability scans by an approved scanning vendor, on a schedule | Not done. Whether one is required is the acquirer's call. | A |
| Every backend that can reach the data is known, current and scanned | True for this repo. Any retired copy must also be removed from the host. | A |
| Every sensitive change writes an audit row in the same step as the change | Pay links and paid marks do. Some other write paths do not yet. | A |
| Audit rows cannot be changed or deleted, even by the server's own database role | Not yet | A |
| A list of every script on a page that holds a payment frame, with a reason for each, and a way to notice if the page changes | The script rules are strict, but there is no change alarm | B |
| The phone app keeps its session out of backups and encrypted at rest | Out of backups: built in this audit, ships on its own. Encrypted at rest: not yet. | B |
| Advisor devices that show a card number are managed and locked down | Not applicable today | Path 4 |
| Log review on a schedule, and logs kept for the period the standard asks | Logs exist. No review routine. | A-EP and up |

## 6. Rules that do not change

1. Bringing back any card handling needs a new decision from Gyasi (BRD §10).
2. No client-facing billing, ever (BRD §10.5).
3. Any new payment SDK or vendor gets a written security review first.
4. If a card path is chosen, start from Path 1 or 2. Do not build Path 3 or 5.

## 7. Sources

Read from the PCI Security Standards Council's own pages on 2026-12-22.

- PCI DSS v4.0.1 is the current version in the Document Library. Its future-dated requirements
  took effect 31 March 2025.
  https://www.pcisecuritystandards.org/document_library/
- SAQ A changes of January 2025 (script requirements removed, a new eligibility rule added):
  https://blog.pcisecuritystandards.org/important-updates-announced-for-merchants-validating-to-self-assessment-questionnaire-a
- FAQ 1588, what the new SAQ A rule covers: https://www.pcisecuritystandards.org/faqs/1588/
- FAQs 1291, 1292, 1293 and 1443, which form fits which design. The first three date from 2014
  to 2015, before v4.0.1:
  https://www.pcisecuritystandards.org/faqs/1291/ (and /1292/, /1293/, /1443/)
- 2026 bulletin on FAQ 1331 (always confirm with the party you validate to):
  https://www.pcisecuritystandards.org/wp-content/uploads/2026/08/2026_FAQ_1331_Bulletin_FINAL.pdf

Not confirmed, and so left out: the full list of SAQ types, the publication date of v4.0.1, how
often validation is due, whether outside scans are required on each path, and the exact
requirement numbers behind section 5.

## 8. What the December 2026 audit did not cover

- A live penetration test or an outside vulnerability scan.
- Real traffic load.
- The iOS build (compiled only) and any run on a real phone.
- Settings held only in the hosting dashboards, which the audit could not read back.
