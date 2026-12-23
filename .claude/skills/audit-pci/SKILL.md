---
name: audit-pci
description: Verify a code change keeps card data out of the app. Since 2026-10-16 the app holds no cardholder data at all (no vault, no Stripe); clients pay suppliers through advisor-entered https pay links. Checks the Go service, the Kotlin app, SQL and the API contract for card numbers being accepted, stored, logged or displayed, plus the pay-link guards (https only, advisor-only writes, audited) and Travefy-invoice/billing creep. Triggers on "audit PCI", "is this PCI safe?", or after any change touching payment_milestone, pay links, messages that may carry card numbers, or anything card-adjacent.
---

# audit-pci

## Purpose

Keep card data out of Story-Tail. Since 2026-10-16 (BRD §10, Data-Model §9 and §18) the app
never accepts, stores, logs or displays a card number. There is no card vault and no payment
vendor. Clients pay each supplier through a pay link on the payment milestone: the supplier's own
page, or a Travefy invoice that carries supplier cost only.

With no card channel, there is nothing in the app to assess today (our reading; confirm with the
acquirer or the card brands). One card field would change that. How a card would be taken points
to a form:

| How a card would be taken | Form it points to | Where that comes from |
|---|---|---|
| Redirect to a processor's page, or the processor's own iframe | SAQ A | PCI SSC FAQs 1291 and 1292 |
| A form our page builds with script, or posts straight to the processor | SAQ A-EP | PCI SSC FAQs 1291 to 1293 |
| Card numbers touch our own systems, a vault of our own included | SAQ D | Our reading; confirm with the acquirer or the card brands |

What the FAQs do say about that last row: a merchant that stores, processes or transmits card
numbers on its own systems cannot use SAQ A, and every form except SAQ D is for less complex
setups (FAQ 1443).

FAQs 1291 to 1293 date from 2014 and 2015, before PCI DSS v4.0.1, and SAQ A changed in 2025, so
read the current pages before planning anything. PCI SSC tells merchants to confirm the right form
with their acquirer or the card brands. Never tell anyone the business "is SAQ A": the app takes
no cards today, and this repo records no filing or assessment. Confirm with the owner.

## When to use

- Before any merge that touches `payment_milestone`, the pay-link code on web or mobile, or the
  message, email and push paths (clients type card numbers into messages).
- After any migration that adds a column a person can type into on a payment surface.
- If anyone proposes a card table, a card SDK, Stripe, or a "view card" feature. That needs a new
  BRD decision from the owner, not a code review.
- On request: "audit PCI", "is this PCI safe?", "PCI check".

## Procedure

Run every command from the repo root. Each one should run without a "No such file" error. If one
does not, the path moved: fix this skill, because a check that reads nothing is not a pass.

1. **The scans pass, and still catch what they claim.** CI runs the same ones.
   ```bash
   for s in scan_card_columns scan_card_fields scan_pan scan_secrets; do
     python3 .github/scripts/$s.py --self-test && python3 .github/scripts/$s.py || echo "FAILED $s"
   done
   ```
   - `scan_card_columns.py`: column names and card tables in every SQL file under `supabase/`.
   - `scan_card_fields.py`: Go struct fields and tags, Kotlin properties, string keys in both,
     input names in `web/pages`, contract properties.
   - Each script's header lists what it cannot see. Read the change for those by eye.
   - `scan_pan.py`: Luhn-valid numbers in tracked files. It skips `docs/`, `design/`, `.claude/`
     and `.github/`.
   - If the change adds to an `ALLOWED` or `FIXTURES` list in one of these, read why. A name that
     holds card data is never a safe name.

2. **No card tables or SDKs came back.**
   ```bash
   grep -rniE "payment_card|card_authorization|authorization_request|card_use_event|stripe" \
     web/internal web/pages web/cmd web/go.mod mobile/shared/src mobile/androidApp/src \
     mobile/gradle/libs.versions.toml contracts/openapi.yaml package.json
   ```
   Four lines are expected: an old audit event name in `clientdetail_test.go`, comments in
   `TripDetailScreen.kt` and `AccountDocumentsScreen.kt` that say the card tables are gone, and a
   drawing note in `StoryTailGlyph.kt`.
   Anything else is a defect. Old migrations still name the tables they later drop, so for SQL
   read only the migrations this change adds.

3. **No card form.** `scan_card_fields.py` reads the pages in `web/pages`. This also covers markup
   written inside Go, which it does not.
   ```bash
   grep -rniE 'autocomplete="cc-|(name|id)="[^"]*(card[_-]?(num|no|exp|holder)|cvv|cvc|security[_-]?code)' \
     --include="*.html" --include="*.go" web/pages web/internal
   ```
   It should print nothing.
   `TestNoTravelerPageAsksForACard` in `web/internal/handlers/client/pages_test.go` guards the
   traveler pages.

4. **Payment and lead text refuses card numbers.** `pay_url`, `paid_reference` and `paid_note`
   are refused twice: by `web/internal/domain/paylink`, and by a CHECK that calls
   `text_has_card_digits` (Data-Model §9.5). Lead messages work the same way through
   `web/internal/domain/lead`.
   ```bash
   grep -rn "paylink\.Read" --include="*.go" web/internal/api/fn/agenttrip | grep -v "_test\.go"
   grep -rn "HasCardNumber" --include="*.go" web/internal/domain/paylink web/internal/domain/lead
   grep -rn "no_card_digits" supabase/migrations
   ```
   A new free-text field on a payment surface needs both halves.

5. **Card numbers typed into a message are masked wherever the words leave the thread.** The rule
   is `web/internal/domain/carddigits` (Data-Model §18.1a), with a Kotlin twin in
   `AgentNotifications.kt`.
   ```bash
   grep -rnE "MaskCardNumbers\(|maskCardNumbers\(" --include="*.go" --include="*.kt" \
     web/internal mobile/shared/src/commonMain | grep -v "_test\.go"
   ```
   Beside the two functions themselves, expect calls in `domain/push` (two), `domain/email` (three: title, lines, message bodies),
   `api/fn/emailinbox` (one) and `AgentNotifications.kt` (two). A new way out for message text
   needs one too.

   Then check the stored message. Do not assume any of this is built. Look for each part on the
   branch you are auditing, and if one is missing, report it as a finding:
   - The send path refuses a message that holds a card number (first command).
   - The `message` table has a CHECK on `body` that does the same (second command).
   - A migration masks card numbers in messages that were stored earlier. Look for it by eye.
   ```bash
   grep -rnE "carddigits\.|HasCardNumber" --include="*.go" web/internal/api/fn/tripmessage
   grep -rnE "text_has_card_digits\(.*body" supabase/migrations
   ```
   No output from the first command means that part is missing. The second one matches lead
   messages too, and those do not count here. Only a CHECK on the `message` table does.

6. **Pay links stay safe.**
   ```bash
   grep -rn "agent_set_milestone_pay_url" --include="*.go" --include="*.sql" web/internal supabase
   grep -rn "PaySiteName" --include="*.go" web/internal/handlers
   ```
   - `https://` only, enforced by `paylink.ReadPayURL` and by a CHECK. Pages set the link only
     through the strict pay-link setter in `web/internal/page/url.go`.
   - Only the advisor writes them, through `agent_set_milestone_pay_url` (service role only).
     Clients can read `pay_url` and `paid_reference`. They never write, and never read `paid_note`.
   - Every add, change and removal writes an `audit_event` row in the same transaction. A no-op
     writes nothing.
   - The client sees the link's host, so a look-alike domain cannot pass as the real one.
   - "I've paid" only posts a trip message. Only the advisor marks a milestone paid.

7. **The tests behind steps 4 to 6 pass.**
   ```bash
   (cd web && go test ./internal/domain/carddigits ./internal/domain/paylink ./internal/domain/push \
     ./internal/domain/email ./internal/domain/lead ./internal/api/fn/agenttrip \
     ./internal/api/fn/emailinbox ./internal/handlers/agent/trips ./internal/handlers/client)
   ```
   The SQL half is `supabase/tests/payment_pay_links.sql` and `supabase/tests/rls_leads.sql`. CI's
   Supabase job runs both.

8. **No client billing (BRD §10.5).** No "charge client", invoice entity, fee or merchant flow. A
   Travefy invoice link carries supplier cost only, and the app stores only the link.

9. **Logging.** No handler logs a request body, a message, a note or a link on these paths:
   ```bash
   grep -rniE "\blog\.|slog\." --include="*.go" web/internal/api/fn/agenttrip \
     web/internal/api/fn/tripmessage web/internal/api/fn/emaildispatch web/internal/api/fn/emailinbox \
     web/internal/api/fn/pushdispatch web/internal/api/fn/leadmessage \
     web/internal/handlers/agent/trips web/internal/handlers/client | grep -v "_test\.go"
   ```
   Read what each new line passes. An error's type or a short code is fine. A decode error printed
   whole can quote the text it failed on, which is why the function-reply logs print `%T`.

10. **Report.** Use PASS or FAIL on each line, with the file and line for anything not PASS.
    ```
    PCI scope audit, <date>, <commit>
    1. Scans and self-tests
    2. No card tables or SDKs
    3. No card form
    4. Payment and lead text refuses card numbers (Go + SQL)
    5. Message text masked on the way out (push, email, phone), refused on the way in (Go + SQL)
    6. Pay links: https only, advisor-only, audited, host shown
    7. Tests
    8. No client billing
    9. No body logging on payment or message paths
    Overall: PASS / FAIL
    ```

## What this skill never does

- Approves code that accepts, stores, logs or displays a card number, in whole or in part,
  anywhere in our systems. (Last 4 digits included: there is no card to describe. The masker's
  own output is the one exception.)
- Approves a pay link a client can write, or a pay-link change with no audit row.
- Lets a merge proceed if any check fails.
- States a PCI rule from memory. Look it up at pcisecuritystandards.org and cite the page.
