# GroomyGaadi — Architecture Decision Records

Status legend: **Accepted** (binding for all agents) · **Proposed** (awaiting owner approval) · **Superseded**.
Changing an Accepted ADR requires a new ADR, approved by A0 (Product Owner / Scrum Master).

---

## ADR-001 Greenfield, monorepo, modular monolith — Accepted
- Repo was empty at Sprint 0 (no stack, no deployment config, no domain). Build from scratch.
- One git monorepo. One deployable backend (modular monolith) + three Next.js apps. No microservices.
- Package manager: **pnpm workspaces** (JS) + one **Go module** (`services/api`).

```
/apps/web          Next.js — public site + customer account & booking      (owner A2; visual system A1)
/apps/mechanic     Next.js PWA — mechanic app, mobile-first                 (owner A4)
/apps/ops          Next.js — operations control centre + workshop           (owner A5)
/services/api      Go — HTTP API, WebSocket gateway, background workers     (owner A3; modules below)
/packages/contracts OpenAPI 3.0.3 spec (source of truth) + generated TS client (owner A3; changes via A0)
/packages/ui        design tokens, Tailwind v4 theme, shared React primitives (owner A1)
/packages/config    shared tsconfig / eslint / prettier                       (owner A0)
/infra              docker-compose (Postgres+PostGIS, MinIO), deploy assets   (owner A0 → A7 in S6)
/docs               product, architecture, design, QA, ops documentation
```

## ADR-002 Backend = Go — Accepted (product owner decision, Sprint 0)
- Go (latest stable), `chi` router, `pgx/v5`, `sqlc` (type-safe SQL), `goose` migrations (timestamp-versioned
  files to avoid cross-agent collisions), `log/slog` structured logs.
- **OpenAPI-first:** `oapi-codegen` generates the chi **strict server interface** + models from the bundled spec.
  Request validation via `kin-openapi` middleware + domain validation in services.
- Single binary, role selected by env `GG_ROLE=api|worker|all` (default `all` locally).
- Why Go over FastAPI/Rust: transactional job enqueue (ADR-006), cheap concurrent WebSockets (ADR-008),
  single-binary deploy. Rust's extra safety isn't needed for this domain and slows iteration.

## ADR-003 Frontend = Next.js (App Router) + TypeScript + Tailwind v4 — Accepted
- Three separate apps so each surface has its own UX, auth audience and agent owner.
- Shared design system from `packages/ui` (CSS variables + Tailwind v4 `@theme`), no third-party admin templates.
- API access: each app proxies `/api/*` → Go API (Next rewrites in dev, reverse proxy in prod), so the session
  cookie is **first-party per app origin**, no CORS. Typed client generated from OpenAPI (`openapi-typescript` +
  `openapi-fetch`). Server Components forward the cookie server-side.
- Mechanic app is an installable **PWA** with offline mutation queue (ADR-010).

## ADR-004 Database = PostgreSQL 17 + PostGIS + btree_gist — Accepted
- PostGIS for service-zone geofences (`geography` points/polygons, `ST_Covers`, distances).
- `btree_gist` for exclusion constraints (double-booking prevention, ADR-005).
- IDs: UUIDv7 (time-ordered). Human booking reference: `GG-` + 6 chars Crockford base32 (unique).
- Money: **integer paise** (`bigint`, field suffix `_paise`). Never floats. Currency fixed INR.
- Time: store `timestamptz` (UTC). Business timezone **Asia/Kolkata** for slots, reminders, reports.
- Every mutable aggregate has `version int` for optimistic concurrency; state changes use guarded `UPDATE … WHERE
  state = $expected` and fail loudly on 0 rows.

## ADR-005 Booking concurrency & double-booking prevention — Accepted (rev. 2, after A7 review R1)
Two independent guarantees, both enforced **in the database inside one transaction**:
1. **Zone slot capacity** (ops throttle): `slot_capacity` rows (zone × local date × slot start). Hold/confirm does
   `SELECT … FOR UPDATE` on the row, checks `reserved < capacity`, increments. Released on cancel/expiry per policy.
2. **Mechanic time** (real supply): every hold/confirm **reserves a specific eligible mechanic** by inserting an
   `assignments` row with status `RESERVED` (internal, not yet offered to the mechanic). The table has
   `EXCLUDE USING gist (mechanic_id WITH =, tstzrange(reserved_from, reserved_to) WITH &&) WHERE (status IN
   ('RESERVED','PENDING_ACCEPTANCE','ACCEPTED'))`. `reserved_from/to` = job window incl. travel + buffer.
   This closes the cross-zone overbooking hole: a mechanic covering two zones can never be sold twice.
   If no eligible mechanic can be reserved ⇒ `409 SLOT_UNAVAILABLE` + alternative slots.
- Dispatcher may keep the auto-reserved mechanic or swap to another eligible one; **offering** moves it to
  `PENDING_ACCEPTANCE` (mechanic notified). Customer-visible stage `MECHANIC_ASSIGNED` is set only on `ACCEPTED`.
- Lock order (deadlock avoidance): slot_capacity row → mechanic row (`FOR UPDATE`) → insert assignment → booking.
- Displayed availability = min(zone capacity remaining, eligible mechanics free for window incl. travel/buffer).
  Frontend availability is advisory only; confirm re-validates server-side.
- Slot **hold** (10 min, configurable) bridges selection → confirmation; expired holds release capacity and the
  RESERVED assignment via job. Anti-hoarding: holds require login; max 1 active hold per vehicle, 2 per customer.
- All booking mutations require `Idempotency-Key` (ADR-009).

## ADR-006 Reliable async work = River (Postgres-backed queue) as transactional outbox — Accepted
- Domain service writes state change + `domain_events` row + River job(s) in the **same transaction**
  (`InsertTx`). If the tx commits, the work will run; if it rolls back, nothing is sent. This is our outbox.
- River provides retries with exponential backoff, max attempts, scheduled jobs (`ScheduledAt`), uniqueness
  (dedupe), cancellation (`JobCancelTx`) and discarded (dead-letter) jobs, all visible to ops.
- **Reminders**: a `scheduled_reminders` row (booking_id, kind, fire_at, schedule_version, status) per reminder +
  scheduled River job. `bookings.schedule_version` increments **only** when slot time or service location changes
  (not on every edit — A6/A7 review R2). On execution the job re-checks the row is still `PENDING`, the booking is
  not cancelled and `schedule_version` matches; otherwise it marks the row `SKIPPED` and no-ops (defence-in-depth
  for scenario 20 even if cancelling the job raced).
- No Redis in MVP. Revisit only if measured load requires it.

## ADR-007 Domain events, audit log, timeline — Accepted
- `domain_events` (append-only): `id, aggregate_type, aggregate_id, type, payload jsonb, actor_id, actor_role,
  occurred_at`. Drives the customer timeline, realtime fan-out, notifications and analytics.
- `audit_log` (append-only): every staff/mechanic/admin mutation + all auth/security events, with before/after diff,
  IP, user agent, session id. Never updated or deleted by application code.
- Canonical event names (dot.case, past tense), extended by A3 in `docs/architecture/DOMAIN_MODEL.md`:
  `booking.held, booking.confirmed, booking.rescheduled, booking.cancelled, booking.address_changed,
  booking.stage_changed, assignment.offered, assignment.accepted, assignment.rejected, assignment.expired,
  assignment.released, tracking.location_updated (realtime only, not persisted as event), inspection.submitted,
  estimate.sent, estimate.decided, estimate.revised, workshop.transfer_requested, workshop.stage_changed,
  payment.captured, payment.failed, payment.refunded, invoice.issued, warranty.activated,
  warranty.claim_opened, warranty.claim_resolved, support.ticket_opened, support.ticket_updated`.

## ADR-008 Realtime = WebSockets + Postgres LISTEN/NOTIFY fan-out + polling fallback — Accepted
- Client gets a 60-second single-use ticket (`POST /v1/realtime/ticket`), connects `GET /v1/realtime?ticket=…`.
- Server authorizes every channel subscription (`booking:{id}`, `mechanic:{id}`, `ops:dispatch`).
- Multi-instance fan-out via `pg_notify('gg_realtime', …)`; payloads are small (ids + type), clients refetch.
- Fallback: `GET /v1/bookings/{id}/tracking` polled every 15s when WS is down; UI shows "last updated" always.
- Location: accepted **only** for an assignment in `MECHANIC_ON_THE_WAY`/`MECHANIC_ARRIVED` (and workshop pickup/
  delivery legs) with sharing enabled by the mechanic; latest point stored, trail retained 7 days (configurable);
  sharing auto-stops on arrival+inspection start. No location ⇒ UI says so; never interpolate fake positions.

## ADR-009 API conventions — Accepted
- Base path `/v1`. JSON, `snake_case` fields. Audience-scoped prefixes:
  `/v1/auth/*` · `/v1/public/*` (catalogue, serviceability, slots — no auth) · `/v1/me/*` (customer) ·
  `/v1/mechanic/*` (mechanic) · `/v1/ops/*` (staff) · `/v1/webhooks/*` (providers, signature-verified) ·
  `/v1/realtime*`.
- Errors: RFC 9457 `application/problem+json` `{type,title,status,detail,code,errors[{field,message}]}`; `code` is
  a stable machine string (e.g. `SLOT_UNAVAILABLE`, `NOT_SERVICEABLE`, `ESTIMATE_NOT_APPROVED`).
- Pagination: cursor — `?limit=&cursor=` → `{items:[…], next_cursor}`.
- `Idempotency-Key` (UUID) **required** on: booking hold/confirm/reschedule/cancel, estimate decisions, payment
  order creation, all mechanic mutations. Scoped by **(principal id, key)** so one user can never replay another's
  response. Stored with request hash + response for 24h; replay returns stored response; same key + different body
  ⇒ 422 `IDEMPOTENCY_KEY_REUSED`.
- Optimistic concurrency: mutable resources return `version`; mutations accept `If-Match`/`version` ⇒ 409 on stale.

## ADR-010 Mechanic offline resilience — Accepted
- PWA keeps an IndexedDB outbox of mutations (each with client-generated Idempotency-Key + client timestamp) and
  replays in order when online; media uploads are retried per file. Job progress is server-authoritative; the app
  never discards un-synced work and shows sync state per item.

## ADR-011 Identity, sessions, RBAC — Accepted
- Phone + OTP for all audiences. OTP generated server-side (6 digits, CSPRNG), stored as HMAC hash, 5-min expiry,
  max 5 verify attempts, resend cooldown 30s, per-phone + per-IP rate limits. Delivered via `OTPSender` adapter
  (SMS DLT template; WhatsApp authentication template optional).
- Customers self-register. Mechanics and staff accounts are **created by admins only**; OTP login refused for
  unknown/suspended staff numbers (generic response to avoid enumeration).
- Sessions: opaque 256-bit token, stored hashed (`sessions` table: audience, device label, ip, ua, last_seen,
  expires, revoked_at). Cookie `gg_session` httpOnly, Secure (prod), SameSite=Lax, per app origin. Sliding 30-day
  expiry for customers, 14-day for mechanics, 12-hour for staff. Users can list/revoke sessions.
- Roles: `CUSTOMER, MECHANIC, DISPATCHER, WORKSHOP_MANAGER, SUPPORT_AGENT, FINANCE, ADMIN`. Permissions are
  checked in application services (not only middleware) and **resource-scoped**: customers see only their own data;
  mechanics see only jobs with an active/past assignment to them, and customer phone/address only while the
  assignment is ACCEPTED and not older than 24h after completion (masked otherwise). Calls go through a masked
  number when the telephony provider supports it.
- CSRF: SameSite=Lax + Origin check on all non-GET requests.
- Rate limiting: OTP request/verify limits are **Postgres-backed** (correct across instances). General API limits
  are in-memory token buckets per instance (MVP runs one API instance; revisit with Redis when scaling out).

## ADR-012 Provider adapters (no fake success) — Accepted
Go interfaces in `services/api/internal/providers/*`, selected by env:
| Capability | Default real adapter | Dev adapter |
|---|---|---|
| OTP/SMS | MSG91 (DLT templates) | `sandbox` |
| WhatsApp | Meta WhatsApp Cloud API (approved templates) | `sandbox` |
| Voice | Exotel | `sandbox` |
| Payments | Razorpay (Orders, Checkout, Payment Links, Refunds, webhooks) | `sandbox` |
| Maps/geocode/ETA | Google Maps Platform | `sandbox` (pin-drop + haversine, labelled "approximate") |
| Object storage | S3-compatible (MinIO locally) | MinIO |
| Email (optional) | SMTP / provider | log |
| Vehicle registration lookup | none configured (authorized provider TBD) | disabled |
- `sandbox` adapters record every message/payment in a `sandbox_outbox` table and the ops console marks them
  "SANDBOX — not delivered". **The API refuses to start with any sandbox adapter when `APP_ENV=production`.**
- Real adapters are implemented against official documented APIs; they are not "done" until verified with real
  credentials (tracked in RELEASE_CHECKLIST).

## ADR-013 Files & media — Accepted
- Direct-to-storage presigned PUT (15 min) after server creates a `media` record (owner, purpose, declared type/size).
- Allowlist: jpeg/png/webp/heic ≤ 15 MB, mp4/mov ≤ 200 MB. Server verifies object size/type on `complete`; EXIF
  GPS stripped by a background job; downloads via short-lived presigned GET after authorization.

## ADR-014 Pricing & catalogue are data, not code — Accepted
- Services, packages, price rules (by vehicle segment / fuel), labour rates, parts, GST rates/HSN-SAC, travel
  charges, warranty policies, cancellation policy, slot rules, reminder offsets live in DB, editable in ops.
- A booking stores an immutable **price snapshot** (line items + tax breakdown) at hold/confirm time.
- Seed data is marked `is_draft_business_data=true` and shown in ops as "requires business approval".

## ADR-015 Team workflow — Accepted
- Agents work in the shared workspace on the current sprint branch (`sprint-N/<topic>`), each only inside the
  directories it owns (ADR-001 table and `PROJECT_PLAN.md`). Shared files (OpenAPI root, migrations index,
  `pnpm-lock.yaml`, `go.mod`) change only through their owner; cross-owner changes are requested via A0.
- Only A0 commits, after reviewing each agent's report and diff. Sprint branches merge to `main` locally after
  tests pass. Nothing is pushed to a remote without product owner approval.
- No secrets in git; `.env.example` documents every variable.

## ADR-017 Canonical enumerations — Accepted (all agents MUST use these exact values)
- `booking_drafts.status`: OPEN, CONVERTED, ABANDONED (server-saved journey ⇒ failed-booking recovery).
- `booking_holds.status`: ACTIVE, CONVERTED, EXPIRED, RELEASED.
- `bookings.status`: CONFIRMED, CANCELLED, CLOSED. `bookings.fulfilment_mode`: DOORSTEP, WORKSHOP.
- `bookings.stage`: exactly MASTER_BRIEF §3.6 doorstep + workshop names (BOOKING_CONFIRMED … PAYMENT_COMPLETED,
  PICKUP_SCHEDULED … VEHICLE_DELIVERED). Exceptions (delay, unreachable, parts unavailable…) are `escalations`
  records + flags, never extra stages. Cancellation is `status=CANCELLED` (stage frozen at last value).
- `assignments.kind`: SERVICE, PICKUP, DELIVERY. `assignments.status`: RESERVED, PENDING_ACCEPTANCE, ACCEPTED,
  REJECTED, EXPIRED, RELEASED, COMPLETED.
- `estimate_revisions.status`: DRAFT, SENT, DECIDED, SUPERSEDED, EXPIRED. `estimates.kind`: DOORSTEP_ADDITIONAL,
  WORKSHOP_REPAIR. Decision outcome: APPROVED_ALL, APPROVED_PARTIAL, REJECTED, CLARIFICATION_REQUESTED.
  Line decision: PENDING, APPROVED, DECLINED, DEFERRED. Line kind: LABOUR, PART, CONSUMABLE, FEE.
- `workshop_transfers.status`: REQUESTED, CUSTOMER_APPROVED, CUSTOMER_DECLINED, PICKUP_SCHEDULED, PICKED_UP,
  AT_WORKSHOP, RETURNED, CANCELLED. `job_cards.status`: OPEN, IN_PROGRESS, ON_HOLD, QC_PASSED, CLOSED.
  `job_card_tasks.status`: PENDING, IN_PROGRESS, DONE, BLOCKED.
- `payment_orders.status`: CREATED, ATTEMPTED, PAID, EXPIRED, CANCELLED. `payments.status`: AUTHORIZED, CAPTURED,
  FAILED, REFUNDED, PARTIALLY_REFUNDED; `payments.application`: APPLIED, EXCESS. `payments.method`: UPI, CARD,
  NETBANKING, WALLET, PAYMENT_LINK, CASH. `refunds.status`: PENDING, PROCESSED, FAILED.
- `invoices.status`: DRAFT, ISSUED, PARTIALLY_PAID, PAID, VOID. `invoices.kind`: INVOICE, CREDIT_NOTE.
- `warranties.status`: ACTIVE, EXPIRED, VOID. `warranty_claims.status`: OPEN, UNDER_REVIEW, APPROVED, REJECTED,
  RESOLVED, CLOSED.
- `support_tickets.status`: OPEN, IN_PROGRESS, WAITING_CUSTOMER, RESOLVED, CLOSED; `category`: COMPLAINT, REFUND,
  WARRANTY, DELAY, DISPUTE, GENERAL; `priority`: LOW, NORMAL, HIGH, URGENT.
- `escalations.type`: NO_MECHANIC, ASSIGNMENT_EXPIRED, ASSIGNMENT_REJECTED, MECHANIC_UNAVAILABLE, DELAY,
  CUSTOMER_UNREACHABLE, NOTIFICATION_FAILED, PAYMENT_MISMATCH, PARTS_UNAVAILABLE, WORKSHOP_OVERRUN,
  PICKUP_DELAYED, EVIDENCE_MISSING, DISPUTE; `escalations.status`: OPEN, ACKNOWLEDGED, RESOLVED.
- `mechanics.verification_status`: PENDING_DOCUMENTS, UNDER_REVIEW, VERIFIED, REJECTED, SUSPENDED.
  `mechanics.availability`: OFFLINE, AVAILABLE, ON_JOB, ON_BREAK.
- `scheduled_reminders.status`: PENDING, FIRED, CANCELLED, SKIPPED, FAILED. Notification & delivery statuses: as
  defined in `docs/architecture/NOTIFICATIONS.md`.
- Roles: CUSTOMER, MECHANIC, DISPATCHER, WORKSHOP_MANAGER, SUPPORT_AGENT, FINANCE, ADMIN.

## ADR-018 Contract granularity — Accepted
- OpenAPI **3.0.3** (oapi-codegen / kin-openapi support 3.0 reliably; 3.1 unverified — A7 R5).
- Sprint 0 fixes conventions, shared components and **full** paths for Sprint 1–2 scope, plus a complete endpoint
  inventory (`packages/contracts/ENDPOINTS.md`) for later sprints. Each later sprint starts by detailing its
  endpoints from the inventory (A3), reviewed by A0 before implementation.
- Test-only API `/v1/test/*` (sandbox outbox inspection, clock control) is compiled in only for `APP_ENV=local|test`.

## ADR-016 Testing — Accepted
- Go: unit tests for domain rules; integration tests against a real Postgres (docker compose, per-test schema/DB);
  concurrency tests for booking/assignment; webhook signature/idempotency tests.
- Web: Vitest for components/utilities; Playwright E2E for the 10 critical journeys (MASTER_BRIEF §14) running
  against real API + sandbox adapters.
- A task is DONE only when its acceptance criteria pass and tests are green in CI-equivalent local run.

## ADR-019 Sprint 1 implementation amendments — Accepted (amends ADR-002, ADR-005/006, ADR-011, ADR-018)
Recorded before identity work so every deviation from Sprint 0 is explicit. No other approach changes are planned for S1.
1. **Persistence:** pgx v5 SQL inside module packages. **sqlc deferred** (ADR-002 amended): generated code adds a build
   step and PostGIS / exclusion-constraint SQL is clearer hand-written. Revisit in S2 when booking queries grow.
2. **HTTP server:** oapi-codegen **non-strict chi server** (`chi-server`) instead of strict mode (ADR-002 amended).
   Operations not built yet embed `api.Unimplemented` and answer a bare **501**. Strict mode is re-evaluated in S2.
3. **River deferred to S2** (ADR-006 outbox). S1 sends no notifications, so no outbox worker is needed yet.
4. **Next.js apps and `packages/ui` deferred** (S1-06/07). Backend contract first; web follows.
5. **Contract changes:**
   - `authVerifyOtp` no longer takes `challenge_id`; it verifies by `phone_e164` + `audience` + `code`.
     `authRequestOtp` returns only `resend_after_seconds` (no identifier that could reveal a registered number).
   - Added request/response schemas for profile PATCH, vehicle create/update, and public makes/models.
   - `Vehicle` response gains `colour` and `nickname`.
   - **No new error code.** Duplicate registration uses existing `ALREADY_EXISTS` (409), not `REGISTRATION_ALREADY_EXISTS`.
   - `publicGetService.description` carries `short_description`; long copy waits for the S2 detail page.
   - `publicListServices?zone_id` returns `VALIDATION_FAILED` until serviceability ships. It is never silently ignored.
6. **OTP and session rules (ADR-011 numbers filled in):**
   - 6-digit code from CSPRNG; stored as HMAC-SHA256 keyed by `OTP_PEPPER` over `phone|audience|code`.
   - TTL 5 min; 5 wrong attempts lock the challenge (`OTP_LOCKED`); resend cooldown 30 s.
   - Every well-formed request returns 202 with `resend_after_seconds: 30`, whether or not a code was sent.
   - Unknown numbers self-register only as CUSTOMER. MECHANIC and STAFF need an existing account with the matching role.
   - **Proposed rate limits** (Postgres fixed windows, counted before eligibility): phone request 5/h, IP request 30/h,
     phone verify 10/15 min, IP verify 100/15 min. Confirmed by the owner on 2026-12-09 as proposed (implemented in `services/api/internal/identity/service.go`).
   - Session token: 256-bit opaque, only SHA-256 stored. Sliding idle expiry: CUSTOMER 30 d, MECHANIC 14 d, STAFF 12 h,
     extended at most once per 5 min. Session audience must match the route audience exactly.
   - Client IP comes from `RemoteAddr`. `X-Forwarded-For` is not trusted until a trusted-proxy setting exists.
7. **CSRF:** every non-GET/HEAD/OPTIONS request must carry an `Origin` header exactly equal to an `APP_ORIGINS` entry.
   A missing `Origin` is rejected.
8. **Sandbox OTP adapter:** writes each code to `sandbox_outbox`, payload includes the code (intended for local dev and
   tests). Refused at config load and in the constructor when `APP_ENV=production`. No production OTP provider exists yet,
   so production cannot start with OTP enabled. This is intentional.
9. **Seed data:** every commercial value (prices, GST SAC/HSN codes, warranty text, segments) is `is_draft_business_data = true`
   pending PRD B2/B3/B5 approval.
10. **Known gaps carried to S1 follow-up or S2 (not hidden):**
    - No admin endpoint to create MECHANIC/STAFF accounts yet. Tests create them directly in SQL.
    - Addresses CRUD and media presign/complete are not built.
    - Pricing engine (line snapshots, GST split) is not built. S1 only exposes the segment labour lookup.
    - General API rate limiting (in-memory token bucket) is not built.
    - The `Secure` cookie flag applies outside `local` and `test` only.
11. **Migrations:** `00001_schema.sql` is `SCHEMA.sql` verbatim, wrapped for goose. Its Down is not reversible.
    `00002_seed_catalogue.sql` is the draft seed with fixed UUIDs.
12. **Addendum (2026-12-09, S1 web and addresses). Supersedes items 4 and 10 where they conflict:**
    - **Addresses built:** list/create/patch/archive with `version` concurrency, one default per customer (DB partial unique index),
      10 active addresses max, IDOR-safe 404s. Contract: `Address` requires `geocode_source`, with optional `location_accuracy_m` and `access_notes`.
    - **Web shell built (`apps/web`):** homepage, catalogue, service detail, sign-in, account profile, vehicles, addresses. Calls the API through the same-origin `/api` rewrite (ADR-003).
      Customer routes redirect to sign-in on 401. Vehicle edit keeps the model fixed (remove and re-add to change it).
    - **Chivo Mono self-hosted** (`apps/web/app/fonts/`, OFL). Newsreader and Archivo load via `next/font/google`.
    - **Still deferred:** admin MECHANIC/STAFF provisioning (S2), media presign/complete (needs MinIO, ADR-013), pricing engine,
      idempotency middleware, River worker, general rate limiting, `Stepper`/`Timeline`/`Sheet`/`Toast` primitives (S2).
    - **Interim AI imagery wired (2026-12-09).** The homepage establishing band uses `hero-doorstep-service.jpg` at 1024 px. This is below the 3200 px master minimum in DESIGN_SYSTEM §13 and is tracked there as an open gap.
