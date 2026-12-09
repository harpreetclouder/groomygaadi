# GroomyGaadi — Test Strategy

Owner: A7 (QA, security, performance) · Task: S0-07 · Status: **DRAFT for blueprint review (S0-08)**
Binding inputs: ADR-002/005/006/008/009/010/011/012/013/016, MASTER_BRIEF §12–14, PRD §3–5.
Scenario catalogue (25 bottlenecks, test IDs `SC-nn-x`, invariants, proposed additions, risks, PO decisions):
`docs/qa/SCENARIOS.md`. Items marked **†** are proposals listed in SCENARIOS §27.

---

## 1. Goals and principles
1. Prove the A7 acceptance bar (§9–10): critical flows covered, **no cross-customer exposure, no double booking, no
   duplicate payment processing**, plus all 25 scenarios and the 10 critical journeys (T1–T10).
2. **Real Postgres** (17 + PostGIS + btree_gist) for anything involving transactions, locks, constraints, River or
   LISTEN/NOTIFY. No DB mocks for those paths.
3. Providers only through **sandbox adapters** (ADR-012). Real-provider verification is a RELEASE_CHECKLIST activity
   with real credentials, never simulated in CI.
4. Tests assert **visible outcomes** (problem `code`, timeline entry, escalation, delivery record) — SCENARIOS §0.1.
5. Deterministic: injected clock, seeded data, unique per-test identities, no fixed sleeps.
6. Never weaken a test to make a build pass (§15, ADR-015). A red critical test blocks DONE.

## 2. Test pyramid and tooling

| Layer | Scope | Tooling | Location | Gate |
|---|---|---|---|---|
| Go unit | Domain rules: state machines, pricing/GST (integer paise), slot generation, reminder offsets (IST), fee/eligibility rules, masking, signature helpers | `testing` + `testify/require`, table-driven, `-race`; native fuzzing (`go test -fuzz`) for phone/reg-no normalisation, cursor decoding, webhook payload parsing | `services/api/**/_test.go` | PR |
| Go integration | Services + repositories + River + HTTP handlers on real Postgres + MinIO | `//go:build integration`, `internal/testkit` (§2.1–2.3) | `services/api/**` | PR |
| Concurrency | Locks, exclusion constraint, idempotency, webhook races | `testkit.Race` (§4), `-race -count=N` | `services/api/**` (`TestConcurrency_*`) | PR (count 5), nightly (count 50) |
| Contract | Every API request/response vs bundled OpenAPI; operation/status coverage; authz matrix completeness | `kin-openapi` `openapi3filter` validating client; redocly lint; codegen drift check | `services/api/internal/testkit`, `e2e/authz/` | PR |
| UI component | Screens & primitives: loading / empty / error / success, forms, a11y roles | Vitest + Testing Library + `user-event`, MSW handlers typed from the generated client | `apps/*`, `packages/ui` | PR |
| E2E | T1–T10 + scenario E2E cases across three apps | Playwright (projects §2.6), `@axe-core/playwright` | `e2e/` | PR subset, nightly full |
| Load | NFRs (§6) | k6 | `e2e/load/` | nightly smoke, pre-release full |
| Frontend perf | LCP/CLS on public pages | Lighthouse CI (`@lhci/cli`), mobile + 4G throttling | `e2e/lighthouse/` | nightly |
| Security | §5 matrix | integration tests + govulncheck, `pnpm audit`, gitleaks, golangci-lint (gosec), OWASP ZAP baseline, Trivy (S6) | mixed | PR / nightly |

Ownership: A7 builds `internal/testkit` and `e2e/` (A3 reviews testkit); feature agents write unit/component tests
for their code; A7 writes scenario, concurrency, security, contract-coverage, E2E and load suites.

### 2.1 Go integration DB isolation — template database cloning
- Compose service `postgres-test`: same PostGIS image/major version as production, tmpfs data dir, `fsync=off`,
  `synchronous_commit=off`, `full_page_writes=off` (test only).
- Once per `go test` run, `testkit/db` ensures `gg_tmpl_<migrations-hash>` exists: `goose up` + `base` reference seed.
  Reused across runs until migrations change.
- **Per test package:** `TestMain` runs `CREATE DATABASE gg_<pkg>_<rand> TEMPLATE gg_tmpl_<hash>` and drops it at
  the end. Tests within a package use unique IDs/phones, so `t.Parallel()` is safe.
- **Per test (opt-in):** `testkit.NewDB(t)` clones a private DB for tests that mutate global config (slot rules,
  zones, policies) and for every concurrency test.
- Postgres refuses to clone a template that has open connections: the harness never connects to the template after
  building it, and serialises `CREATE DATABASE` with an advisory lock.
- Rejected: transaction-rollback isolation — River jobs, concurrency tests and LISTEN/NOTIFY need committed data.

### 2.2 River
- Enqueue assertions with `rivertest` helpers (`RequireInsertedTx`, `RequireInserted`, `RequireManyInserted`,
  `RequireNotInserted` — confirm names against the pinned River version): job kind, args, `ScheduledAt`, unique opts.
- Execution: unit-style by calling the worker's `Work(ctx, job)` directly; integration-style by running a real client
  and `testkit.RunJobsUntilIdle(t, kinds...)`. Scheduled jobs are made due with `testkit.MakeDue(jobID)` (sets
  `scheduled_at` to now) — never by sleeping.
- Retries: tests configure small max attempts / fast backoff and assert `attempt`, recorded errors and final
  `discarded` state; cancellation asserts `river_job.state = 'cancelled'` after `JobCancelTx`.

### 2.3 Time
- Domain services and workers take a `Clock` interface; tests use a fake clock. Domain SQL receives time as a parameter
  instead of calling `now()` where a test must control it (request to A3).
- All date maths are tested with runner `TZ=UTC` to prove Asia/Kolkata handling is explicit.
- E2E cannot move server time; it relies on config (short windows in the `e2e` seed) and `MakeDue`-style test hooks (§9).

### 2.4 Contract conformance
- Bundled spec (`packages/contracts`, redocly) is the oracle. `testkit.APIClient` wraps an `http.RoundTripper` that
  validates **every** request and response with `openapi3filter.ValidateRequest/ValidateResponse`. A test fails on an
  undocumented status, schema mismatch, wrong content type, or a problem response without a documented `code`.
- **Coverage gate:** the client records `(operationId, status)` pairs. CI fails if any operation has no test, or a
  documented 4xx/409/422 `code` is never exercised (explicit allowlist with justification).
- **Authz completeness:** every `operationId` must appear in `e2e/authz/matrix.yaml` (role → expected outcome);
  missing entries fail CI (drives SEC-13).
- **Drift:** regenerate Go strict-server stubs and the TS client, then `git diff --exit-code`; `tsc --noEmit` in all apps.
- Dependency on risk R5 (OpenAPI 3.1 support in `oapi-codegen`/`kin-openapi`): resolved by the S1 spike before
  contract tests are built.

### 2.5 UI component tests (Vitest)
- Every screen: loading, empty, error (each problem `code` mapped to copy), success. A confirmation is rendered only
  from an API response (A2 acceptance: no fake confirmations).
- Money from paise, dates in Asia/Kolkata independent of runner TZ, OTP input, stepper, timeline status rendering for
  every §3.6 stage. MSW handlers are typed by the generated client so mocks cannot drift from the contract.

### 2.6 E2E (Playwright)
- Projects: `mobile-chromium` (Pixel 7), `mobile-webkit` (iPhone 14 descriptor — WebKit engine, not a real iOS
  device), `desktop-chromium` (1440×900). Customer web: all three. Mechanic PWA: mobile projects; offline and
  service-worker cases Chromium only. Ops console: desktop only.
- Multi-actor journeys: one `BrowserContext` per actor (customer, mechanic, ops) with its own base URL and session.
  One test per journey logs in through the UI with OTP read from the sandbox; others use an API login fixture.
- Fixtures: `api` (typed client), `sandbox` (messages, payments, faults — §9), `factory` (customers, vehicles,
  bookings in a given stage, created through the public API).
- Waiting: web-first assertions and `expect.poll` only; `page.waitForTimeout` banned by lint rule.
- Geolocation via `context.setGeolocation` + granted permission. Realtime is asserted twice: with WebSocket (update
  ≤ 5 s) and with `/v1/realtime*` blocked via `context.route` to force the 15 s polling fallback (update ≤ 20 s,
  "last updated" visible).
- Artifacts: trace on first retry, video + screenshot on failure.

### 2.7 Accessibility
- `@axe-core/playwright` on every journey page, tags `wcag2a, wcag2aa, wcag21a, wcag21aa, wcag22aa` (as supported by
  the pinned axe-core); **serious/critical violations fail**, moderate are reported.
- Keyboard-only run of T1 on desktop; focus management for sheets/dialogs; `eslint-plugin-jsx-a11y` in lint.
- Manual screen-reader spot checks (VoiceOver iOS, TalkBack Android) for new screens each sprint (A1/A2 with A7).

---

## 3. Critical E2E journeys (MASTER_BRIEF §14)

### 3.1 Shared seed `e2e` (deterministic; loaded by the API seed command before Playwright global setup)
- Zones: Z1 JP Nagar (polygon + 560078), Z2 Jayanagar; out-of-zone reference address in Whitefield (560066).
- Catalogue: Periodic service — full-service package (doorstep, warranty-eligible, 30 days); Brake inspection & repair
  (doorstep inspection, workshop-capable). DRAFT prices.
- Slot rules: 08:00–19:00 IST, 60-min starts, capacity 2 per zone-slot, cut-off 2 h, hold TTL 10 min, acceptance
  window **60 s** (shortened for E2E), reminder offsets 24 h / 2 h / 30 m.
- Mechanics: M1, M2 VERIFIED (Z1, all skills); M3 VERIFIED (Z2); M4 SUSPENDED; M5 UNVERIFIED.
- Staff: one account per role (DISPATCHER, WORKSHOP_MANAGER, SUPPORT_AGENT, FINANCE, ADMIN).
- Phones from a reserved synthetic range; each test generates its own customer phone (parallel-safe).
- Tests book the first available **next-day** slot (avoids cut-off and midnight-IST flakiness).

### 3.2 Notification assertions
`sandbox.expectMessage({ to, channel, template, bookingRef })` polls `GET /v1/test/sandbox/messages` (backed by
`sandbox_outbox`, ADR-012) until found or 15 s. Template keys come from A6's `NOTIFICATIONS.md`. Negative assertions
("no reminder after cancel") are made on state (reminder `CANCELLED`/`SKIPPED`, job `cancelled`) and then by forcing
the job due and asserting no new outbox row — never by waiting for absence.

Legend: **C** customer web · **M** mechanic PWA · **O** ops console.

### T1 Register → vehicle → service → slot → book → confirmation
- **Preconditions:** `e2e` seed; new phone.
- **Steps:** C home (mobile) → Book a service → phone → OTP from sandbox → profile → add vehicle (catalogue
  brand/model) → Periodic service → problem text + 1 photo → address pin in Z1 → serviceable → slot → cost breakdown →
  confirm. Reload confirmation; press back and confirm again.
- **Assertions:** confirmation shows `GG-XXXXXX` equal to API; booking CONFIRMED / `BOOKING_CONFIRMED`; zone-slot
  reserved +1 (ops slot view); 3 reminders PENDING at correct IST times; reload/re-confirm returns the **same** booking
  (Idempotency-Key); ops board shows it Unassigned via realtime; axe clean on every step.
- **Notifications:** customer WA booking confirmation with ref.
- **Unlocks:** S2 (register + vehicle parts in S1).

### T2 Admin assigns mechanic → mechanic gets WhatsApp/SMS → accepts
- **Preconditions:** CONFIRMED booking (factory).
- **Steps:** O dispatcher opens Unassigned → suggestions list M1, M2 (never M4/M5) → assign M1. M M1 sees offer with
  locality only (no phone/address) → accept.
- **Assertions:** PENDING_ACCEPTANCE → ACCEPTED; stage `MECHANIC_ASSIGNED` only after accept; expiry job no-ops;
  M1 now sees phone/address; C tracking shows mechanic profile + verification badge; ops board updates live.
- **Notifications:** mechanic WA (or SMS fallback) assignment; customer "mechanic assigned" **after** acceptance only.
- **Unlocks:** S2 at API level (accept via API), S3 full UI.

### T3 Mechanic starts journey → customer sees tracking → arrives
- **Steps:** M start journey (geolocation granted, start point set) → 3 geolocation updates → arrive → start inspection.
  C tracking page open throughout; repeat with WebSocket blocked.
- **Assertions:** stages `MECHANIC_ON_THE_WAY` → `MECHANIC_ARRIVED`; marker moves; ETA labelled approximate (sandbox
  maps); "last updated" always shown; after inspection start, location sharing has stopped (tracking returns no live
  position); ping with sharing disabled rejected.
- **Notifications:** customer "journey started", "arrived".
- **Unlocks:** S3.

### T4 Inspect → evidence → estimate → customer approves → service starts
- **Steps:** M checklist → 2 before photos → finding → estimate with 3 lines (1 safety-critical) → send. C opens
  estimate from message link → views evidence → approves 2 of 3 lines with safety acknowledgement for the declined one.
  M sees approved lines → start service.
- **Assertions:** sent revision immutable (edit → 409); decision record has actor, time, IP, device; direct API call to
  start the declined line → 422 `ESTIMATE_NOT_APPROVED`; stage `SERVICE_IN_PROGRESS`.
- **Notifications:** customer "estimate ready"; mechanic "approval received".
- **Unlocks:** S3.

### T5 Complete → QC → invoice → payment → warranty activation
- **Steps:** M attempts completion without after-photos (blocked) → uploads → QC checklist → submit. C opens invoice →
  pays via sandbox checkout (success).
- **Assertions:** 422 `EVIDENCE_REQUIRED` first; invoice lines = base + approved lines, GST itemised; one
  `payment.captured`; stage `PAYMENT_COMPLETED`; `invoice.issued`; `warranty.activated` with start/end per policy.
- **Notifications:** payment confirmation, invoice, warranty info.
- **Unlocks:** S4 up to invoice/payment; warranty assertions added in S5 (R14).

### T6 Major repair → approval → pickup → workshop → repair → QC → delivery
- **Steps:** M inspection flags workshop required → transfer request. C approves transfer estimate. O dispatcher assigns
  pickup (M2). M2 handover checklist + photos + customer confirmation → picked up. O workshop manager: intake →
  diagnostics → repair estimate. C approves. O repair → QC → ready → schedule delivery. M2 out for delivery → delivered
  with customer confirmation → C pays.
- **Assertions:** every workshop stage appears in the customer timeline in order with timestamps; skipping a stage →
  409; pickup without handover evidence → 422.
- **Notifications:** pickup scheduled, picked up, at workshop, repair estimate ready, ready for delivery, out for
  delivery, delivered.
- **Unlocks:** S4.

### T7 Reschedule → old reminders cancelled → new reminders scheduled
- **Steps:** C reschedules a booking with an ACCEPTED mechanic to a new slot.
- **Assertions:** old reminders CANCELLED and jobs `cancelled`; 3 new reminders at new IST offsets; capacity moved
  (old −1, new +1); assignment kept if mechanic free, otherwise RELEASED + DISPATCH escalation; forcing an old reminder
  job due ⇒ SKIPPED and no outbox row; forcing the new T−24h due ⇒ exactly one message.
- **Notifications:** customer + mechanic "rescheduled".
- **Unlocks:** S2 (API + customer UI); mechanic UI view S3.

### T8 Cancel → mechanic notified → slot released per policy
- **Steps:** C opens cancel → quote shows ₹0 (> T−2 h) → confirm. Variant inside fee window shows the configured fee.
- **Assertions:** CANCELLED; slot visible again in public slot search; assignment RELEASED; reminders cancelled;
  job removed from M's list (S3).
- **Notifications:** mechanic cancellation (WA/SMS, Push); customer confirmation.
- **Unlocks:** S2; mechanic UI part S3.

### T9 Duplicate payment webhook → processed once
- **Steps:** C pays via sandbox with `webhook=duplicate×3`; variants: webhook before client callback, after it, and
  `payment.captured` + `order.paid` for the same payment.
- **Assertions:** one capture applied, one invoice, one customer payment message; every webhook delivery got 2xx; all
  duplicate events recorded as duplicates. Bulk of the matrix is integration-level (§4 C7–C8).
- **Unlocks:** S4.

### T10 Warranty claim → admin review → resolved
- **Steps:** factory: completed + paid booking with active warranty. C opens claim with photo. O support reviews →
  approves → rework booking created → resolve. Variant: claim after warranty end is blocked with reason.
- **Assertions:** claim states OPEN → UNDER_REVIEW → APPROVED → RESOLVED; rework booking ₹0 with capacity reserved.
- **Notifications:** customer message on each transition.
- **Unlocks:** S5.

Runtime target: PR subset (T1–T10 on `mobile-chromium` + ops on `desktop-chromium`) ≤ 15 min with 4 workers; full
project matrix nightly.

---

## 4. Concurrency test design
Harness `testkit.Race(t, n, fn)`: n goroutines, each with its own pooled connection (pool size ≥ n + 2), released
together by closing a start channel; results collected and asserted; always run with `-race`. After every case the
SQL invariants I1–I10 (SCENARIOS §26) run.

| ID | Case | Expected |
|---|---|---|
| C1 | Last capacity: capacity k ∈ {1, 2, 5}, 50 parallel holds/confirms by distinct customers (service layer and HTTP) | Exactly k succeed; rest 409 `SLOT_UNAVAILABLE` + alternatives; `reserved = k`; zero 5xx; no `40P01` surfaced |
| C2 | Hold expiry job vs confirm at the expiry boundary | Exactly one outcome; capacity consistent |
| C3 | Two customers reschedule into each other's slots / zones | No deadlock (ordered locking); capacities consistent |
| C4 | Same mechanic assigned to n bookings with pairwise-overlapping windows, plus some non-overlapping | One overlapping assignment wins; all non-overlapping succeed; `23P01` ⇒ 409 `MECHANIC_TIME_CONFLICT`, never 500 |
| C5 | Accept vs expiry; accept vs dispatcher release | Exactly one terminal transition |
| C6 | Idempotency: (a) sequential replay; (b) 10 concurrent with same key + body; (c) same key, different body; (d) same key, different user; (e) key older than 24 h | (a) identical status + body, one side effect; (b) one execution, others replay or 409 `IDEMPOTENCY_IN_PROGRESS`, never two side effects; (c) 422 `IDEMPOTENCY_KEY_REUSED`; (d) independent, no response leakage (R8); (e) new execution blocked by domain state guard |
| C7 | Same signed webhook ×5 concurrently + ×3 sequentially (T9) | One capture; every delivery 2xx |
| C8 | Client verify vs webhook: webhook-first, verify-first, concurrent, and two event types for one payment | One capture in each order; identical final snapshot (booking, payment, invoice, events) |
| C9 | Reminder worker vs cancel ×200 (SC-20-d) | Invariant I4 holds |
| C10 | Estimate decision on r1 vs mechanic sending r2 | Decision bound to r1 or 409; never applied to r2 content |
| C11 | Offline replay vs ops cancel/reassign | Replay 409/404 ⇒ conflict state; no partial writes |

Flake guard: concurrency tests run `-count=5` on PR and `-count=50` nightly; a single failure is a defect, not a flake.
HTTP-level contention is also exercised by k6 P2 (§6).

---

## 5. Security test matrix
ASVS mapping uses **OWASP ASVS 4.0.3** chapters at **Level 2** (re-map if the team adopts ASVS 5.0).

| ID | Area | Test | Level / tool | ASVS |
|---|---|---|---|---|
| SEC-01 | OTP brute force | 5 wrong verifies invalidate the OTP; 6th attempt (even correct) fails with generic error; new OTP required | integration | V2 |
| SEC-02 | OTP lifecycle | Expires at 5 min (fake clock); single use; CSPRNG 6 digits; stored as HMAC only | unit + integration | V2, V6 |
| SEC-03 | OTP limits | Per-phone + per-IP limits and 30 s resend cooldown ⇒ 429 + `Retry-After`; enforced across 2 API instances (Postgres-backed, R4) | integration | V2, V11 |
| SEC-04 | Enumeration | Mechanic/ops OTP request for unknown, suspended and valid numbers: identical status/body; same code path; nightly timing comparison over 50 requests | integration | V2 |
| SEC-05 | SMS pumping | Non-+91 numbers rejected (D12); per-IP daily cap; spike alert | integration | V11 |
| SEC-06 | Session fixation | Attacker-set `gg_session` before login is ignored; new 256-bit token after verify; old value invalid | integration | V3 |
| SEC-07 | Revocation | Logout, "sign out other devices", suspension ⇒ tokens rejected on next request | integration | V3 |
| SEC-08 | Cookie flags | HttpOnly, Secure (prod config), SameSite=Lax, Path=/, **no Domain**; `__Host-` prefix in prod (R10) | integration + E2E | V3 |
| SEC-09 | Audience binding & expiry | Customer token on `/v1/mechanic/*` or `/v1/ops/*` rejected; sliding 30 d / 14 d / 12 h with fake clock | integration | V3, V4 |
| SEC-10 | Realtime | Ticket single-use, 60 s, bound to session; channel subscription authorised per resource; WS Origin checked; `ticket` redacted from access logs | integration | V3, V13 |
| SEC-11 | IDOR | Generated from OpenAPI: every path-param operation × {owner, other customer, mechanic, each staff role, anonymous} vs `matrix.yaml`; cross-customer ⇒ 404 | contract + integration | V4 |
| SEC-12 | Mechanic scope | Unassigned job 404; PENDING_ACCEPTANCE locality only; ACCEPTED full; COMPLETED ≤ 24 h full; > 24 h masked; REJECTED/EXPIRED/RELEASED masked | integration | V4, V8 |
| SEC-13 | Masking everywhere | Same rules on REST, realtime payloads (ids only), media GET presign, mechanic notification templates, ops exports | integration | V8 |
| SEC-14 | Location | Ingestion only for own assignment in allowed stages with sharing on; customer reads own booking only while active; trail staff-only | integration | V4, V8 |
| SEC-15 | Staff roles | Permission matrix (e.g. SUPPORT_AGENT no pricing/refund; FINANCE no dispatch; DISPATCHER no warranty decision; WORKSHOP_MANAGER workshop only) enforced in services — calling the service directly, bypassing middleware, still denies | integration | V4 |
| SEC-16 | Immutability | Completed jobs, sent estimate revisions, issued invoices; app DB role lacks UPDATE/DELETE on `audit_log`, `domain_events` | integration | V4, V7 |
| SEC-17 | Mass assignment | Read-only/unknown fields (`status`, `price_paise`, `customer_id`, `mechanic_id`) ⇒ 400 (`additionalProperties: false`) | contract | V5, V13 |
| SEC-18 | Input validation | Schema on all inputs; domain rules (E.164 +91, pincode, reg no, coordinates in India bbox, lengths, enums); fuzzing of parsers | unit (fuzz) + contract | V5 |
| SEC-19 | Injection | sqlc parameterised queries only (CI grep forbids string-built SQL); fuzz filter/search params | static + fuzz | V5 |
| SEC-20 | Stored XSS | Payloads in problem description, notes, names rendered inert in all three apps; lint forbids `dangerouslySetInnerHTML` | E2E + lint | V5 |
| SEC-21 | Business limits | Negative/zero/overflow money and quantities ⇒ 400; server computes all totals; pagination `limit` capped; tampered cursor ⇒ 400 | unit + contract | V5, V11 |
| SEC-22 | Upload type spoofing | Declared `image/jpeg` but HTML/SVG/ELF/polyglot ⇒ rejected at `complete` by content sniffing; SVG never allowed | integration | V12 |
| SEC-23 | Upload size | Object larger than declared or allowlist limit ⇒ rejected and deleted at `complete`; presign over limit ⇒ 422 | integration | V12 |
| SEC-24 | Upload path & access | Server-generated object keys (client filename never in key); sanitised `Content-Disposition`; PUT presign bound to one key, 15 min; bucket private (anonymous GET 403); GET presign only after authz | integration | V12 |
| SEC-25 | Upload hygiene | EXIF GPS stripped after processing; per-user/booking upload rate limit; orphaned uploads cleaned | integration | V8, V12 |
| SEC-26 | Webhook forgery | Razorpay: missing/invalid signature ⇒ 4xx, no state change, security audit; signature over **raw** body (re-serialised JSON fails); tampered amount rejected | integration | V13 |
| SEC-27 | Webhook replay | Same event id ⇒ 2xx no-op; different event for same payment ⇒ no-op (R7); unknown order ⇒ 2xx + recorded for reconciliation | integration | V11 |
| SEC-28 | Other callbacks | WhatsApp status signature verified; unsigned provider callbacks treated as hints and confirmed via provider API (R13) | integration | V13 |
| SEC-29 | Rate limits | OTP, slot search, holds (active-hold cap, R3), payment order create, presign, realtime ticket, location ping (≥ 5 s), lead capture ⇒ 429 + `Retry-After` | integration + k6 | V11 |
| SEC-30 | CSRF | Non-GET without Origin or with foreign Origin (incl. sibling subdomain) ⇒ 403; webhooks exempt; no GET operation has side effects (spec lint + review) | integration | V4, V13 |
| SEC-31 | Security headers | All apps + API: CSP without inline scripts (nonce), HSTS (prod), `X-Content-Type-Options`, `Referrer-Policy`, `frame-ancestors 'none'`, `Permissions-Policy` (geolocation/camera only on mechanic app), `Cache-Control: no-store` on authenticated API | E2E + ZAP baseline | V14 |
| SEC-32 | Production guardrails | Binary with `APP_ENV=production` refuses to start with any sandbox adapter, a missing secret, or `/v1/test/*` mounted; staging config has no `/v1/test/*` | integration (boot binary) | V14 |
| SEC-33 | Error handling | No stack traces / SQL / internal ids in problem responses; 5xx expose request id only | contract | V7 |
| SEC-34 | Logging | No OTP, session token, full phone or address in logs (captured `slog` output); security events audited: login ok/fail, OTP lockout, role change, suspension, waiver, refund | integration | V7 |
| SEC-35 | Secrets | gitleaks on every change set + full history nightly; `.env.example` placeholders only | CI | V14 |
| SEC-36 | Dependencies | `govulncheck ./...` (fail on reachable vulns); `pnpm audit --prod --audit-level=high`; container image scan (Trivy) in S6 | CI | V14 |
| SEC-37 | Data protection (DPDP) | Retention jobs delete location trail (7 d) and OTP records (30 d) but respect evidence hold; consent recorded before non-transactional messages; export/delete via support workflow | integration | V8 |
| SEC-38 | Static analysis | golangci-lint incl. gosec; ESLint security + a11y rules | CI | V5, V14 |

**ASVS L2 coverage summary:** V1 via ADR/threat review at S0-08 and S6-01 · V2 SEC-01–05 · V3 SEC-06–10 · V4
SEC-11–16, 30 · V5 SEC-17–21, 38 · V6 SEC-02 (CSPRNG/HMAC/token hashing) · V7 SEC-16, 33, 34 · V8 SEC-12–14, 25, 37 ·
V9 TLS/HSTS config check in S6 · V10 SEC-35, 36 · V11 SEC-03, 05, 21, 27, 29 + §4 · V12 SEC-22–25 · V13 SEC-10,
17, 26, 28, 30 · V14 SEC-31, 32, 35, 36. S6-01 adds a manual review against the full L2 checklist.

---

## 6. Performance plan

### 6.1 Targets
| Metric | Target | Source |
|---|---|---|
| API reads p95 | < 300 ms at MVP load | PRD §4 |
| Public pages LCP (mobile, 4G) | < 2.5 s | PRD §4 |
| API writes (hold/confirm/decision) p95 | < 500 ms | proposed (A0/PO) |
| Realtime ping → customer view p95 | < 2 s | proposed |
| Error rate | < 0.5 % under load, 0 % 5xx in contention runs | proposed |
| CLS / TBT | < 0.1 / < 200 ms | proposed |

**Load model (D10, draft until PO confirms):** launch peak 300 bookings/day, ~40 in the busiest hour, 100 mechanics,
500 concurrently tracked bookings. Tests run well above this to leave headroom.

### 6.2 k6 scenarios
| ID | Scenario | Shape | Pass/fail thresholds |
|---|---|---|---|
| P1 | Slot search burst (serviceability 30 %, slots 60 %, catalogue 10 %; varied zones/dates/services) | `ramping-arrival-rate` 5 → 50 rps over 2 min, hold 5 min, spike to 100 rps for 1 min | p95 < 300 ms, p99 < 800 ms, `http_req_failed` < 0.5 % |
| P2 | Confirm contention | 300 pre-authenticated customers race for 20 zone-slots (capacity 2) via hold → confirm; 10 % replay the same Idempotency-Key | 0 × 5xx; p95 < 500 ms; teardown check: confirmed per slot = capacity exactly; replays byte-identical; invariants I1/I2 |
| P3 | Realtime | 500 customer WebSockets on `booking:{id}` for 15 min + 100 mechanics posting location every 10 s (10 rps); clients refetch tracking on notify | WS connect success > 99 %; p95 ping → refetched position < 2 s; tracking GET p95 < 300 ms; memory/goroutines stable (< 10 % growth after warm-up); DB connections bounded (LISTEN uses one connection per instance) |
| P3b | Polling fallback | 500 clients polling tracking every 15 s (~33 rps) | p95 < 300 ms |
| P4 | Reminder burst | 2,000 reminders due in the same minute (sandbox providers with 100–300 ms latency) | All dispatched ≤ 5 min; 0 duplicates; queue latency reported |
| P5 | Soak | 60 min mixed traffic at 1× model peak | error < 0.1 %; no memory/connection growth |
| P6 | Frontend | Lighthouse CI on home, catalogue, service detail, slot selection (mobile, simulated 4G) | LCP < 2.5 s, CLS < 0.1, TBT < 200 ms |

WebSocket load uses k6's WebSocket module available in the pinned k6 version (`k6/websockets` or the experimental
module). Environment: production-like sizing (A0, S6), load seed with ~12 months of history (≈ 50k bookings, 100
mechanics, 11 zones), k6 run from a separate host. Results stored as JSON; nightly smoke fails on > 20 % p95 regression
versus the last baseline.

---

## 7. Notification failure testing
Faults are injected through sandbox adapters (`POST /v1/test/providers/{capability}/fault`): `down`, `timeout`,
`http_5xx`, `rate_limited`, `permanent` (e.g. invalid recipient), `async_failed` (accept, then failed status
callback), `latency=<ms>`, `error_rate=<0..1>`.

| ID | Case | Expected (asserted on delivery records, River job state, `sandbox_outbox`, escalations) |
|---|---|---|
| N1 | Transient errors then success | Retries with backoff; one delivery; no fallback |
| N2 | Max attempts exhausted | Job discarded; visible in ops dead-letter view; PLATFORM escalation for CRITICAL class |
| N3 | WA permanent error | SMS fallback exactly once (SC-18-a) |
| N4 | WA async `failed` / no receipt within 5 min | SMS fallback once; duplicate status callbacks ignored |
| N5 | WA and SMS down | In-app timeline still written; mechanic Push; DISPATCH/PLATFORM escalation |
| N6 | Outage outlasts message TTL | EXPIRED, never sent late (SC-19-c) |
| N7 | Duplicate triggers (replayed event, retried job) | One message per (notification, channel) |
| N8 | Reminder vs cancel/reschedule | No stale reminder (SC-20) |
| N9 | Consent / opt-out | Opted-out channel never used for non-transactional messages (rules per A6) |
| N10 | Voice | Max one call per trigger, two per booking/day; quiet hours (D11) |
| N11 | Status callbacks | Signature verified; out-of-order statuses end monotonic |
| N12 | Admin retry from dead-letter | TTL re-checked; audited; no duplicate if the original eventually succeeded |
| N13 | OTP provider down | 503 `OTP_DELIVERY_FAILED`, WA alternative if enabled (SC-19-a/b) |

One E2E case (SC-18-f) proves the failure is visible in the ops console; the rest are integration tests.

---

## 8. Offline mechanic testing (ADR-010)
Playwright `mobile-chromium`, mechanic PWA with its service worker registered.

| ID | Case | Expected |
|---|---|---|
| O1 | Go offline, perform 5 mutations, reload while offline | App shell loads from cache; outbox items persist (IndexedDB) with per-item "pending" state |
| O2 | Reconnect | FIFO replay per job; server receives them in client order; each applied once |
| O3 | Lost acknowledgement (`route.fetch()` then `route.abort()`) | Client retries with the same key; one domain event |
| O4 | Conflict (booking cancelled/reassigned while offline) | Item marked CONFLICT, kept and visible; DISPATCH escalation; later items for that job held |
| O5 | Interrupted media upload | Per-file retry; completion mutation waits for its media (SC-23-e) |
| O6 | Flapping network (toggle every 2 s during sync) | Eventually consistent; no duplicates or reordering |
| O7 | Session expired while offline | Re-login prompt; outbox preserved and replayed after login with original keys |
| O8 | Device clock skew (+2 h via Playwright clock) | Server time authoritative; `client_occurred_at` stored and labelled |

Offline simulation: `context.setOffline(true)`. Whether it also cuts service-worker-originated requests in the pinned
Playwright/Chromium version is confirmed in an S3 spike; if not, requests are aborted with
`context.route(..., r => r.abort('internetdisconnected'))` and the outbox replay must run from page context (which
ADR-010 requires anyway for iOS, R6). Real-device checklist each sprint from S3 (A4 + A7): Android Chrome and iOS
Safari installed PWA — airplane mode mid-job, app killed and reopened, low storage, background → foreground replay.

---

## 9. Test data and environments

| Env | `APP_ENV` | Providers | `/v1/test/*` | Data |
|---|---|---|---|---|
| Local | `local` | sandbox | mounted | `base` + `e2e` seeds |
| CI / test | `test` | sandbox (+ fault injection) | mounted | ephemeral DB per run; template clones |
| Staging | `staging` | real providers in their test modes (e.g. Razorpay test keys) or sandbox | **not mounted** | `base` + synthetic accounts |
| Production | `production` | real only (startup refuses sandbox) | **not mounted** (startup check) | real |

- **Test-only API (`/v1/test/*`)**: sandbox messages query; payment simulation (`captured|failed`, webhook
  `now|delay|duplicate×n|never`); provider fault injection; "make due" for a booking's jobs. Mounted only for
  `local`/`test`, requires `X-GG-Test-Token` from env, absent otherwise (SEC-32).
- **Seeds:** `base` (catalogue, DRAFT business data), `e2e` (§3.1), `load` (volume generator). Factories in Go
  (`testkit/factory`) and TS (`e2e/fixtures/factory`) create state through the public API wherever possible; direct
  DB writes only for setup with no API (e.g. history volume).
- **PII:** synthetic only — reserved phone range, fake names, addresses at public landmarks inside zones. Production
  data is never copied to lower environments (DPDP). Traces/videos therefore contain no real PII.
- Object storage: one MinIO bucket per CI run, deleted afterwards.

---

## 10. CI pipeline
No hosted CI is assumed (nothing is pushed without PO approval, ADR-015): `make ci` is the CI-equivalent local run
(ADR-016) and is reused unchanged by any hosted CI later. A0 owns the Makefile wiring; A7 defines the stage contents.

| # | Stage | Contents | Gate |
|---|---|---|---|
| 1 | Lint & static | golangci-lint (incl. gosec, staticcheck), ESLint (+ jsx-a11y, security), Prettier check, `tsc --noEmit`, redocly lint, codegen drift (`git diff --exit-code`), `sqlc vet`/`sqlc diff`, migrations apply from empty DB, gitleaks (changed files) | Any error fails |
| 2 | Unit | `go test -short -race ./...`; `vitest run --coverage` | Any failure |
| 3 | Integration | Compose up Postgres + MinIO; `go test -tags integration -race ./...` incl. concurrency `-count=5`; invariants | Any failure |
| 4 | Contract | Validating client suite; operation/status coverage report; authz matrix completeness | Missing coverage fails |
| 5 | E2E | Build apps + API, `APP_ENV=test`, seed `e2e`, Playwright PR subset + axe | Any failure (quarantine rules §12) |
| 6 | Security scans | `govulncheck ./...`, `pnpm audit --prod --audit-level=high` | High/critical fails |

**Nightly:** concurrency `-count=50`; full Playwright project matrix; k6 smoke (P1/P2/P3 short); Lighthouse CI;
gitleaks full history; ZAP baseline against staging; timing-based enumeration check (SEC-04).
**Pre-release (S6):** full k6 P1–P6, Trivy image scan, manual ASVS L2 review, real-provider checks from RELEASE_CHECKLIST.

---

## 11. Definition of Done (testing)
A task is DONE only when:
1. Each acceptance criterion maps to at least one test ID, listed in the agent's report.
2. Domain logic has unit tests; DB-touching code has integration tests on real Postgres.
3. Every new/changed endpoint has contract coverage for each documented status and error `code`, and an entry in
   `e2e/authz/matrix.yaml`.
4. Scenario tests (`SC-nn-x`) touching the feature pass; affected T-journeys pass in E2E.
5. No new serious/critical axe violations on touched screens.
6. `make ci` stages 1–6 green locally; no new skipped/quarantined tests without a ticket.
7. Coverage guidance (not a sole gate): domain and service packages ≥ 80 % statements; no decrease on touched packages.
8. Reviewer confirms no assertion was weakened or removed to make it pass.

## 12. Flaky-test policy
- Flaky = passes and fails on the same commit. Playwright runs with 0 retries locally and 1 in CI; a test that only
  passes on retry is reported as flaky (fail-on-flaky where the pinned Playwright supports it).
- First flaky occurrence: ticket created, owner assigned, tagged `@quarantine` (still runs, non-blocking, reported
  every run). Fix or delete-with-replacement within 5 working days or before sprint end, whichever is sooner.
- **Never quarantined:** T1–T10, concurrency (C1–C11), security (SEC-*), payment/webhook tests. A failure there is
  treated as a product defect until proven otherwise.
- Banned: fixed sleeps (`time.Sleep` for sync in Go tests, `waitForTimeout` in Playwright); use `require.Eventually`,
  `expect.poll`, `MakeDue`. Shared mutable fixtures across parallel tests are banned.
- Flaky rate reported in `WORK_PROGRESS.md` at each milestone; > 2 % of E2E runs flaky blocks new E2E work until fixed.

## 13. Rollout by sprint (A7)
| Sprint | Test deliverables |
|---|---|
| S1 | `internal/testkit` (template DB, clock, validating client, River helpers, factories), OpenAPI 3.1 tooling spike (R5), authz matrix scaffold, Playwright + Vitest skeleton, `make ci` stages 1–4, SEC-01–10, 32–36 |
| S2 | Concurrency C1–C6, C9; SC-01–04, 08, 09, 20, 25; T1; T7/T8 at API level + customer UI; notification N1–N8 |
| S3 | T2–T4 full UI; offline O1–O8; realtime + polling fallback; SC-05–07, 10–12, 23, 24; SEC-11–14, 22–25 |
| S4 | T5 (to invoice), T6, T9; C7, C8, C10; SC-13–17; SEC-26–28 |
| S5 | T10, T5 warranty step; SC-21, 22; N9–N13; SEC-37 |
| S6 | Full security review (ASVS L2), k6 P1–P6, Lighthouse, ZAP, Trivy, full E2E matrix green, invariants on staging, RELEASE_CHECKLIST evidence |
