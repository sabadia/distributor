# Distributor Management SaaS: product plan

## 0. Context

A Bangladeshi distributor buys in bulk from companies, stocks, takes shop orders by area, delivers, collects, and runs it all in Excel, which no longer scales. We build a multi-tenant subscription SaaS (mobile, tablet, web, desktop) that replaces it and sells to many distributors.

**Decisions:** everything in the first release; owner loans and draws included; one-time plan = lifetime licence + yearly maintenance (year one included); manual payment approval first, gateway later; **every business rule is configurable per tenant with a default**; development follows `trunk-ship-workflow`.

## 1. Source material

The pilot distributor runs on spreadsheets: a daily settlement sheet per supplying company, a cash book, shop dues, a company account and a purchase order builder, plus salary, attendance, claim and profit sheets. Those files stay outside this repository.

### Pricing methods

A company gets one pricing method with its own dated percentages, tax lines and schemes. No rate is written in code.

- **Markup:** company cost = list price without tax, less a company discount, plus tax and collected tax. Shop price = list price per piece plus a markup.
- **Commission-off:** trade price = rate x 12 / (12 + free pieces) less a cash discount. Distributor price = trade price less commission.

An invoice value that differs from the computed one by rounding is entered as received and the difference is recorded. Shared costs can be split across companies, and fixed costs accrued into daily profit.

## 2. Business flow and structure

```
Company ──invoice──> Godown ──load──> Van ──deliver / spot sale──> Shop
   ▲ payment                             │ return, damage          │
   │                                     ▼                         ▼
   └──claims, incentives── Distributor <── cash, dues ── settlement, day close
SR visits shops on a route → order → delivery same or next day
```
Tenant → Depot → Territory → Area → Route → Shop. Routes have visit weekdays; SRs cover one or more a day so the week covers the territory. **Company** (principal) is a dimension on products, staff, targets, ledgers and profit. Shops can be created and edited by office staff and SRs; no initial shop list is needed.

## 3. Configuration (defaults, all changeable)

Resolution: platform default → tenant → company → product / route / staff override. Changes are dated; old documents keep the rule they were posted with. These are **settings, not a formula builder**, otherwise it becomes Excel again.

| Setting | Platform default |
|---|---|
| Pricing method | Simple trade price |
| Company discount, markup, commission, tax lines | 0 |
| Price for a delivery | Order price |
| Free goods / discount funded by | Set per scheme |
| Extra quantity discount | Manager only |
| Credit | Free, no limit |
| Short cash | Salary deduction |
| Delivery modes | Next day, same day, spot sale |
| Expiry / batch tracking | Off |
| Salary | Basic + allowance × present days − advance − short |
| Commission / target bonus | Off |
| Festival bonus | 50% of basic, twice a year |
| Provident fund | Off |
| VAT invoice | Off |
| Fiscal year, weekend | July–June, Friday |
| Language, print size | Bangla + English, A4 |

Tenant values are data entered into the tenant, never code.

## 4. Roles

Platform: Super Admin, Support (logged, time-limited, tenant-approved), optional Sales agent. Tenant roles are editable permission sets and one person may hold several.

| Role | Does | Must not | Device |
|---|---|---|---|
| Owner | Everything, profit, loans, draws, subscription | — | Phone, desktop |
| Manager | Routes, assignment, approvals, extra discount, day close | Loans, draws | Desktop, phone |
| Accountant | Ledgers, company account, claims, payroll, reports | Change stock | Desktop |
| Cashier | Receive settlement, note count, deposits, expenses | Edit sales | Desktop, tablet |
| Godown keeper | Receive, load, unload, count, damage | See profit | Tablet, phone |
| Supervisor | Track SRs, targets, visits | Edit money | Phone |
| SR | Visit, order, new shop, collect dues, give credit | Change price | Phone |
| Delivery man | Deliver, return, damage, collect, settle | See cost/profit | Phone |
| Driver / helper | Attendance, trip expense | — | Phone (optional) |
| Auditor | Read only | Write | Web |

## 5. Modules (all in first release)

1. **Masters:** companies, brands, product groups, products, units (piece, dozen, bag/carton, weight), shops, routes, staff, vehicles, godowns, expense heads, bank/MFS accounts.
2. **Pricing and schemes:** pricing methods, dated price lists, quantity price, free goods, cash/scratch-card discount, funding source.
3. **Purchase:** order builder against a payment amount and target; receipt with short/damaged/free; return.
4. **Company ledger:** payments, invoices, credits, statement, reconciliation.
5. **Inventory:** append-only movements; saleable / on van / damaged / claim pending; transfer; count with approval; low stock and slow movers; weighted average cost; optional batch/expiry (FEFO).
6. **Orders:** route list, check-in, order with live schemes and stock, no-order reason, new shop, targets.
7. **Delivery:** load sheet → godown confirms → full/partial/refused → returns, damage → unload; spot sale.
8. **Collection and dues:** cash, MFS, bank, cheque; allocation; ageing; optional credit limit; write-off with approval.
9. **Settlement:** per run, sales − discounts − returns − new dues + old dues collected − expenses = expected cash; compare with note count; short → salary, over → income.
10. **Day close:** all settled and balanced, day locked; owner-only reopen, logged.
11. **Cash and bank:** cash book, note count, change money issued and returned, deposits, cheques, reconciliation.
12. **Expenses:** heads, per trip/company, recurring, allocation across companies, approvals.
13. **Loans and owner:** bank, NGO, personal loans, instalments, capital, drawings.
14. **HR and payroll:** attendance, leave, salary formula above, advances, shortages, commission/bonus, festival bonus, provident fund with vesting, payslip, final settlement.
15. **Claims and incentives:** any claim type, built automatically where possible and raised any time; submitted → approved amount → received; periodic company incentives entered with their own type.
16. **Targets:** by company, product group, SR, route; value, unit, KG; configurable periods; memo count, lines per memo, coverage.
17. **Profit:** by day, company, route, SR, product; accrued fixed costs; ROI.
18. **Reports:** the daily sheet as they know it, stock, dues, company statement, cash/bank, P&L, balance sheet, trial balance; PDF/Excel.
19. **Notifications:** push and in-app; SMS optional.
20. **Admin:** users, roles, devices, settings, audit log, data export.
21. **Platform:** signup, trial, plans, payment approval, limits, expiry, broadcast, usage.

## 6. Scenarios

| Area | Scenario → behaviour |
|---|---|
| Order | No stock → warn, backorder or cap. Shop closed → reason. Edit/cancel until loaded |
| Price | Changes after order → order price holds. Company price change on held stock → revaluation and claim |
| Delivery | Partial/refused → back to godown. Postponed → queue. Van breakdown → move run. Spot sale |
| Returns | Damaged → damaged stock → company claim or own loss. Replacement. After day close → new-day entry |
| Money | Partial → due. Cheque bounce → restore due. Bad note → short. Old due collected by another person → credited to the right shop |
| Staff | Absent → reassign. Leaves → final settlement with vesting. Lost phone → revoke device |
| Stock | Count mismatch, theft, fire, flood → approved write-off. Short supply → claim |
| Claim | Approved amount paid in full; unapproved part → user chooses each time: write off or resubmit |
| Company | Contract ends → archive, history kept |
| Sync | Duplicate upload ignored; server rejection returns to the user, never dropped |
| Books | Mistake → reversal, never delete. Backdating only in open days |
| Shop | Duplicate → merge. Closed → deactivate, bad debt |

## 7. Architecture

**Money and stock are ledgers.** Every taka is a double-entry journal and every piece a stock movement. Balances, dues and profit are derived. Posted entries are reversed, never edited.

| Layer | Choice |
|---|---|
| API | Go, Huma v2 on chi, modular monolith, hexagonal, import linter |
| Data | PostgreSQL, pgx + sqlc, goose, `NUMERIC(18,4)` and a decimal type, stated rounding rule |
| Jobs / cache | River (Postgres queue) / Valkey |
| Files, push | S3-compatible (MinIO locally), FCM |
| Ops | Docker Compose, Caddy, nightly backup + WAL, tested restore, OpenTelemetry |
| App | One Flutter codebase: Riverpod, go_router, Drift, dio, client generated from OpenAPI, English + Bangla |

**Tenancy:** shared schema, `tenant_id` on every row and foreign key, Row-Level Security, app role without bypass, cross-tenant tests on every endpoint.

**Offline-tolerant, not offline-first:** routes have reliable internet, so no full sync engine. Field screens cache today's routes, shops, prices and dues; orders, deliveries and collections go to an outbox with client IDs and upload when connected. The server validates everything. Back office is online with server paging.

**Pricing:** server is the source of truth; the app's preview shares one JSON test-case file with the server.

**Security:** phone/email + password (argon2id), short access + rotating refresh tokens, device registration, permission per operation, immutable audit log, maker-checker on reversals and write-offs, GPS only on duty.

**Printing:** PDF to a normal printer (A4, A5, half page) is the v1 standard. Thermal 58/80 mm is optional per tenant.

**Platforms:** Android and **iOS both required**, plus web and desktop. Apple developer account and Mac signing are needed early (Phase 0).

## 8. UI

Monochrome, classic, flat; dense keyboard-friendly tables on desktop (settlement entry as fast as Excel); large targets in the field. Theme system/light/dark, default system. Accent mono (black/white by mode), presets, or system accent where the OS provides one (falls back to mono). Status never by colour alone. Bangla font bundled.

## 9. Subscription

Trial, monthly, yearly (limits by users, companies, depots), lifetime + yearly maintenance. Pay → submit transaction ID and proof → you approve → period extends. Expiry: reminder → grace → read-only with export; data is never deleted or hidden. Same path for unpaid maintenance (put it in the contract). Gateway later behind the same interface. Plan prices are platform data.

## 10. Migration

Start on the 1st of a month. Import products and price lists from a spreadsheet; enter or import **opening balances** (stock, shop dues, company balance, cash, banks, loans, advances, provident fund) with dry run and totals check. No formula history is migrated; old files are the archive.

## 11. Build order (one launch, internal gates; each phase = GitHub milestone, demo to the pilot)

| Phase | Content | Gate |
|---|---|---|
| 0 | Repo, CI, auth, theme, i18n, client generation, signing accounts | Login works on Android, iOS, web, desktop |
| 1 | Tenancy, roles, settings engine, masters, pricing | Both pricing methods reproduce the pilot's price sheet |
| 2 | Ledger core, purchase, company ledger, inventory | A month of a company account reconciles |
| 3 | Orders, routes, field app, outbox | Field day with dropped connections: no loss, no duplicates |
| 4 | Delivery, collection, settlement, day close, printing | A real Excel day replays to the same totals |
| 5 | Cash, bank, expenses, loans, payroll, attendance | Cash book and a payroll month match |
| 6 | Claims, targets, profit, reports | Claim and profit figures match, differences explained |
| 7 | Subscription and platform admin | Signup → pay → approve → expire → renew |
| 8 | Import, hardening, restore test, store releases, pilot | A month parallel with Excel; then sell |

**Verification:** Go unit and real-Postgres integration tests (journals balance, stock matches movements, tenants isolated); pricing test cases with synthetic products and rates (real sheets are replayed locally, outside git); Flutter widget, golden (both themes and languages) and integration tests at phone, tablet and desktop sizes; outbox fault tests; replay of real settlement days; load test with multi-year data.

## 12. How we develop (`trunk-ship-workflow`, mandatory)

**Setup:** `git init`, **private** GitHub repo (approving this plan approves it), GitHub Project, a milestone per phase, an epic with sub-issues per milestone, labels, `.ship-verify`, CI, release-please.

**Every change:** issue → one branch → one PR; worktrees when parallel; verify locally (Go: format, lint, vet, architecture lint, tests; Flutter: format, analyze, tests; regenerate OpenAPI client); intentline draft for non-trivial changes, never affirmed by me; Conventional Commit, `Refs #N`, session trailers; PR states what was and was not verified, one `Closes #N` per issue; self-review; squash-merge only on green CI, wait in the background while taking the next task; remove branch and worktree.

**CI:** only the changed half runs, with one aggregate gate. Private-repo minutes cost money and macOS most, so Apple builds run at release.

**Milestone end:** sub-issues closed, epic updated (verified / not), milestone closed, no stray branches or worktrees, main green.

**I stop only for:** real blockers, spending or paid accounts, production deploys, store publishing, sending anything to the client, destructive actions.

**First actions:** setup → copy this plan to `docs/plan.md` with client names and rates removed → record the initiative in project memory → check and pin library versions (Context7) → Phase 0. Client files and data never enter git.
