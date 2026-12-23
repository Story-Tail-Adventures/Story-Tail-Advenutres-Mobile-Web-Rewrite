# December 2026 Audit: What Was Fixed

Written 2026-12-23. This page lists the fixes from the December 2026 security and speed audit that
were built and then checked.

## What was audited

The code at commit `b09e8626`: the Go service in `web/` (pages and API), the database migrations
and row rules, the phone app, and the CI setup.

The work had three steps:

1. **Find.** Read the code, area by area, and prove each finding with a test or a measurement
   where one was possible.
2. **Fix.** Change the code and add a test where one was possible.
3. **Check.** A separate reviewer, who did not write the fix, tested it again.

Each fix ships in its own area's pull request. It is live only after that pull request is merged
and deployed. Items that are still open are tracked privately until their fixes are public.

With all the fix branches merged together in a trial copy, the Go tests passed in all 88 packages
with the race detector on, and `govulncheck` found no known vulnerabilities. One timing test that
is older than this audit can fail when the machine is busy. It passed 3 times out of 3 on its own.

## API

| ID | What the app does now | How it was shown |
|---|---|---|
| A-01 | A message, internal note or automatic reply with a card number in a standard layout is refused with a kind note, before anything is saved. The web page does not show the number again. | All 231 card layouts in the test set were refused, with 0 database calls. Everyday travel text was refused 0.00% of the time in most groups. The highest was 2.73%, for 16-digit supplier references. |
| A-02 | One client can send at most 5 quote requests an hour and 20 a day. | 50 requests at once from each of two accounts: 5 trips each, the rest told to wait. |
| A-03 | A new testimonial is always a new row. An edit changes only the client's own draft. | The test fails when the fix is taken out. |
| A-05 | Removing a companion writes one audit row, and only for a companion on that client's list. | With the first audit write made to fail, the retry left exactly 1 row. |
| A-08 | The cruise data reader stops at a set size. | The size test fails when the fix is taken out. |
| A-09 | If the app cannot read an account's hold status, it treats the account as on hold. | Confirmed in the separate check. |
| A-11 | Attachment ids in a message must be real document ids. | Confirmed in the separate check. |

## Web pages and sign-in

| ID | What the app does now | How it was shown |
|---|---|---|
| A-15 | If an "I've paid" note is refused, the web page says so and points the traveler to their advisor. | Each kind of refusal showed its own message. |
| B-03 | A signed-in person who changes their password gives the current one first. Somebody who forgot it uses a reset link. Wrong tries are limited to 5 in 15 minutes for each account. | The 6th try was refused without asking the sign-in service. |
| B-05 | Advisor downloads and message endpoints run the same role and second-factor checks as every advisor page. | Confirmed in the separate check. |
| B-06 | Commission and report downloads start only from the site's own pages. | Every other request got a 403, with 0 API calls. |
| B-07 | In production, the server checks the form of its key settings when it starts, and stops if one does not fit. The error names the setting and never shows its value. | 30 wrong setups were refused. 3,000 good ones loaded. |
| B-09 | Pages send one more browser safety header, `Cross-Origin-Resource-Policy: same-origin`. | Confirmed in the separate check. |
| B-12 | One shared rule decides where a sign-in link may return to. | 258 return addresses tried, and 0 left the site. |

For the first round of page fixes, the checker undid 26 single lines, one at a time. A test failed
for 25 of them.

## Web speed

Seven speed fixes sit on their own branch, on top of the API and page fixes. The counts come from
the project's test harness, which counts every call a page makes. A "wait" is a point where the
page stops until a call comes back.

| ID | What changed | Before | After |
|---|---|---|---|
| F-01 | The client dashboard, trip, itinerary and message pages make their reads side by side where the order does not matter. | 9 to 10 waits a page | 4 waits |
| F-02 | The advisor trip page reads the advisor's own row once. | 6 calls, 4 waits | 5 calls, 3 waits |
| F-03 | Posting a message asks who the visitor is once. | 10 calls, 209 ms | 7 calls, 146 ms |
| F-04 | An advisor's API call reads their status along with their row. | 5 calls | 4 calls |
| F-06 | Three public pages that are the same for every visitor are drawn once and kept. | 1.07 to 1.44 MB of memory a view | 81 to 114 KB |
| F-08 | The server reuses its connections to the database service. | 200 new connections per 100 page views | 0 |
| F-11 | The check on where a sign-in link may return to builds its helper once. | 1,151 ns a call | 359 ns |

The F-03 times are with each call set to take 20 ms. Real times depend on the network.

The separate check ran the old and the new server side by side on a local database. Of 59 pages,
58 came out the same. One had lost a row, which was put back and now has a test. The check also
found that a new shortcut reused an answer about the sender for too long. That time was cut to a
quarter of a second, and a test fails if it is made long again. The F-03 times were measured
before that last change and not again after it.

The checker undid 17 single lines, one at a time. A test failed for all 17. Nothing about one
visitor is kept for another.

## Database

All 50 SQL test suites passed with these changes in.

| ID | What the database does now | How it was shown |
|---|---|---|
| C-02 | Locking a client account stops its reads of trips, messages, payments and documents at once, even in a session that is already open. | The same session read 5 trips before the lock, 0 during it, and 5 after the unlock. |
| C-06 | Scheduled jobs on the live service must call an `https://` address. If not, the job fails and sends nothing. | 30 addresses tried. Every plain `http` one outside local development was refused. |
| C-07 | New functions, tables, sequences and views in the app's schema start closed until a migration opens them. | Each kind was made and tested. All 155 functions the apps use still work. |
| C-08, H-05 | Client row rules look up the client once per query, not once per row. | 34 test users across 11 tables: the old and new rules returned the same 137 rows. |
| C-10, H-06 | 26 new indexes cover foreign keys on tables that grow. | All 26 are valid, with no duplicates. |
| C-11 | A daily job keeps 14 days of the scheduled job log. | It removed the 4 test rows older than 14 days and kept the 3 newer ones. |

Database speed was measured on a local copy with about 400 times the sample data. Times are in
milliseconds.

| Client read (C-08, H-05) | Before | After |
|---|---|---|
| Messages | 6.572 | 0.155 |
| Message attachments | 6.145 | 0.145 |
| Trip parts | 1.557 | 0.150 |
| Payment milestones | 0.797 | 0.148 |
| Documents | 0.457 | 0.206 |
| Itineraries | 0.281 | 0.144 |

| Lookup (C-10, H-06) | Before | After |
|---|---|---|
| Messages by sender | 4.728 | 0.007 |
| Trip parts by supplier | 0.776 | 0.032 |
| Commissions by trip part | 0.354 | 0.004 |
| Documents by owner | 0.182 | 0.008 |

With only the small sample data, most client reads got slightly slower, by less than half a
millisecond. The gain comes as the tables grow.

## Phone app

All 441 host tests passed. The Android debug build passed, and the iOS code compiled.

| ID | What the app does now | How it was shown |
|---|---|---|
| D-01 | The saved sign-in session is left out of Android cloud backup and phone-to-phone transfer. | The rule is in both backup files and in the built debug app's manifest. |
| D-02 | Sign-out clears the session on the phone before it tells the server. | The session was already gone in 4 cases where the server failed or never answered. |
| D-03 | A release build stops if its server address is blank or not `https://`. | 35 runs of the build check. Both good addresses passed. Blank and plain `http` ones stopped the build. |
| D-05 | Links open only over `https://`, and very long ones are refused. | A 2,048-character address opened and a 2,049-character one did not. |
| D-06 | Reply and Mark read on a notification need the phone unlocked. | Confirmed by reading the code only. Not run on a phone. |
| D-07 | The dashboard and trip screen load their parts at the same time. | Leaving the screen stopped all 6 reads, in 213 ms. |
| D-09 | A notification opens a trip or thread only if its id has the right form. | Badly formed ids opened nothing. |
| D-11 | Signing out from the authenticator screens also turns off that phone's notifications. | Confirmed in the separate check. |
| D-13 | The advisor photo download stops at 2 MB or 30 seconds. | Tests fail when either limit is taken out of the download helpers. |

## CI and tooling

| ID | What changed | How it was shown |
|---|---|---|
| E-05 | Every GitHub Action is pinned to an exact commit. | All 23 pins match their release tags. |
| E-06 | CI also checks field names in Go, Kotlin and the API contract for card data, and looks for more kinds of card numbers and secrets. | In about 7 million made-up inputs, the new number scan missed nothing the old one caught. |
| E-09 | CI fails if a reviewed Go library changes without its written review. | A swapped library hash made the check fail. |
| E-10 | Dependabot settings match today's stack. | Confirmed in the separate check. |
| E-13 | The main CI workflow has read-only access to the repo, and the deploy scripts take their values as plain data. | Confirmed in the separate check. |
| E-14 | `SECURITY.md` says how to report a problem in private. | The file is in place. |
| E-15 | Git ignores signing keys, service account files and the built server file. | Confirmed in the separate check. |
| E-17 | Old notes in the CI, deploy and hosting files now match the real setup. | Confirmed in the separate check. |
| E-18 | A CI script and an editor guard now also start on Python 3.9. | Both ran on Python 3.9 and 3.13. |
| F-09 | The hosting file sets a memory limit and a cleanup setting for Go. They take effect once the hosting settings are updated. | Peak memory in a heavy local test was 385 MiB with the limit and 518 MiB without it. |
| F-13 | The server file is built without debug tables. | 27,945,954 bytes before, 20,960,642 after: 25% smaller. |

## Editor guards

These guide the coding agent while it edits. They are helpers. The CI scans are the gate.

| ID | What changed | How it was shown |
|---|---|---|
| E-03 | The agent must ask before it pushes code. | No rule was looser than before. |
| E-04 | The agent's database tool is read-only and tied to one project. | Confirmed in the separate check. |
| E-11 | The card data guard checks more file types, and works the same from any folder. | In 388 repeat tests, none was looser than before. |
| E-15 | The agent's file reader may not open signing keys or service account files. | Confirmed in the separate check. |

## Not covered

- A live penetration test or an outside scan.
- Real traffic load.
- The iOS build beyond compiling.
- Runs on a real phone.
- Settings held only in the hosting dashboards.
