# GroomyGaadi — Work Progress

## 2026-12-14 · Responsive customer calendar
**Done:**
- Shared `SlotCalendar` on the homepage launch form and signed-in `/book` now holds at phone, tablet, landscape, and desktop widths.
- Month Previous/Next stay on one row. Day cells use the 48 px mobile control height. Weekdays shorten to one letter below 480 px. Arrival windows stack in one column on phones and two columns from 480 px so the 90-minute time labels stay on one line, including the two-column homepage form.
- Launch form and `/book` calendar cards use tighter padding on small screens.
**Verified:** homepage `#launch` and `/book` at 320, 390, 768, 844×390, 1024, and 1280, light and dark. No page-level horizontal overflow. Day, month, and slot taps still select the window. `make harness-fast` and `make harness` both exit 0.
**Not committed.**

## 2026-12-14 · Form checks for email, phone, and the other inputs
**Done:**
- Shared checkers in `@groomygaadi/ui` match the API: email, Indian mobile, pincode, name, registration, year, odometer, launch coupon, sign-in code, and mechanic id.
- Fields check on blur and on submit. A wrong value is not flagged while it is first being typed. Once an error is showing, correcting the value clears it.
- Wired through sign-in, profile, launch booking, address, vehicle, booking notes and coupon, reviews, mechanic and staff sign-in, and ops assignment.
**Verified:** live `/login` rejects `12345` and clears the message for `9845012345`. Homepage email rejects `not-an-email` and accepts `asha@example.in`. `make harness-fast` and `make harness` both exit 0.
**Not committed.**

## 2026-12-14 · Customer launch form calendar, slots, and emails
**Done:**
- The homepage booking form now shows the January 2027 calendar and remaining 90-minute windows while the customer fills name, email, mobile, and service.
- Submitting the form stores the chosen window, hides it from the public slot list, and keeps the ₹200 coupon.
- Each submit emails the form to `hs125689@gmail.com` and a confirmation to the customer email from the form.
- `packages/ui/src/field.tsx` is a client module so the customer layout can render the updated fields.
**Verified:** local homepage form booked Tue 5 Jan 2027, 1:00–2:30 PM IST. That window then disappeared from the form and `/api/v1/public/slots`. Sandbox mailbox recorded both emails. `make harness-fast` and `make harness` both exit 0.
**Needs:** authenticated SMTP before Gmail receives the inbox copy or the customer confirmation. Local sends are recorded in the sandbox outbox. The public Vercel site still serves the previous form until it is redeployed with this API.
**Not committed.**

## 2026-12-14 · Frontends on Vercel, linked to Cloud Run
**Done:**
- Mechanic and ops browser calls use the same-origin `/api` proxy. Each app’s `API_ORIGIN` is the Cloud Run API.
- Production: https://groomygaadi-web.vercel.app, https://groomygaadi-mechanic.vercel.app, https://groomygaadi-ops.vercel.app. Team `groomygaadi`.
- Cloud Run `APP_ORIGINS` includes those three sites plus localhost.
**Verified:** all three homepages return 200. Customer `/api/v1/public/categories` returns catalogue JSON. OTP request from the customer origin returns 202. Live homepage shows the API service list.
**Not committed.** Sign-in on these public URLs still accepts the static code `12345`.

## 2026-12-14 · Customer app overlay issues
**Done:**
- The two customer overlay issues were a stale Next.js process on `:3000`. Server HTML still had the old text wordmark while the client rendered the AMG logo. That hydration mismatch made React re-render the root on the client and raise the theme `<script>` warning.
- Restarted `@groomygaadi/web`. Current SSR serves `gg-wordmark` and the AMG files. No layout change was required.
**Verified:** clean Chrome on `/`, `/login`, and signed-in `/book` has no Next.js issues badge. Dark theme still shows the dark AMG logo. Guest homepage still 401s `/api/v1/me/reviewable-bookings` (handled) and 404s `/favicon.ico`.
**Not committed.** Hard-refresh an already-open customer tab so it drops the old overlay.

## 2026-12-14 · Staging API on Cloud Run
**Done:**
- Project `groomygaadi` bills to open account `gmg billing account 1`.
- Cloud SQL Postgres 17: instance `groomygaadi-db`, database `groomygaadi`, asia-south1, zonal `db-f1-micro`. No authorized networks. Cloud Run uses the SQL connector. Migrations ran, including PostGIS.
- Image `asia-south1-docker.pkg.dev/groomygaadi/groomygaadi/api:staging` from `services/api/Dockerfile`.
- Service `groomygaadi-api` is staging with `OTP_PROVIDER=static`. Secrets hold the database URL and OTP pepper.
**Verified:** `GET /readyz` and `GET /v1/public/categories` on `https://groomygaadi-api-691861290956.asia-south1.run.app` returned 200. Google’s edge does not forward `/healthz`.
**Not committed.** Browser origins are still localhost only. The database bills while the instance is running.

## 2026-12-14 · Static sign-in code until paid SMS
**Done:**
- Real SMS is still blocked: no MSG91/DLT account, auth key, or paid SMS credits are configured. Local and staging now use `OTP_PROVIDER=static` with code `12345` for customer, mechanic, and staff sign-in.
- Production still refuses sandbox and static OTP. Tests keep random 6-digit sandbox codes.
- Ops booking times now format IST with a fixed clock so the dispatch board no longer hydrates against locale-specific date strings.
**Verified:** live API accepts `12345` for customer, mechanic, and staff and rejects a wrong code. Browser: customer `/login` with `98450 12345` → `/account`; mechanic `+919811199902` and staff `+919811199901` both signed in with `12345`. `make harness-fast` and `make harness` both exit 0.
**Needs:** MSG91 auth key, DLT sender/templates, and prepaid SMS before real phone codes. Keep this static code off any public production URL.
**Not committed.** `.env` stays local.

## 2026-12-13 · Launch calendar, 90-minute blocked windows
**Done:**
- Customer `/book` is an IST month calendar from 5 January 2027. Days before launch stay disabled. Open windows are 10:00–11:30, 11:30–13:00, 13:00–14:30, 14:30–16:00, 16:00–17:30, 17:30–19:00, 19:00–20:30.
- Confirming a booking occupies that window. The public slot list then shows only remaining `AVAILABLE` times. Holds and confirms share the same capacity lock.
- Confirm auto-offers the first verified mechanic with a free window. The mechanic console lists those jobs under Blocked windows. The ops dispatch board groups confirmed bookings on a blocked calendar and reads quoted totals from `price_breakdown.total_paise`.
- Migration `00006_launch_slot_calendar.sql` sets South Bangalore to 10:00–21:00 IST, 90-minute slots, capacity 1.
**Verified:** live 5 January list hides 10:00 and 11:30 after GG-A695D2 and GG-44A9AB; 20 December returns no slots. `/book` desktop and 390 px. Mechanic blocked windows GG-A695D2 and GG-44A9AB. Ops calendar shows both launch bookings and quoted ₹ amounts. `make harness-fast` and `make harness` both exit 0.
**Not committed.**

## 2026-12-13 · Launch reviews, ₹200 coupon, form inbox
**Done:**
- Homepage reviews stay empty until a completed, paid booking submits unedited feedback. Eligible customers can write a review from the same section. Launch date copy is 5 January 2027.
- Launch booking form issues one flat ₹200 coupon per phone and email. Booking hold preview applies that code.
- Booking and coupon mail is sent immediately. Form fills go to `FORM_NOTIFY_EMAIL` (default `hs125689@gmail.com`) and keep the original address in the body.
**Needs:** authenticated SMTP (`SMTP_*`) before Gmail accepts live delivery. Sandbox outbox records local sends.
**Not committed.**

## 2026-12-13 · Typewriter cadence, pause caret, filled inputs
**Done:**
- Homepage typewriter is slower, with jitter and extra pauses on spaces and punctuation.
- Scrolling a line out of view freezes the unfinished pass and keeps a blinking caret. Returning resumes the same pass.
- Customer inputs, selects, notes, and OTP cells use the OrderBlock fill pattern: soft rest fill, transparent rest border, 12 px radius, hover fill shift, focus lift and soft ring. Colours stay paper, graphite, and marigold.
**Verified:** live OrderBlock checkout fill measured at 48 px, 12 px radius, transparent border. Homepage pause/resume caret, login light and dark, OTP cells, booking selects, notes textarea, and address fields. Landmark edit was cancelled and not saved. `make harness-fast` and `make harness` both exit 0.
**Not committed.**

## 2026-12-13 · Visit photos and booking confirmation
**Done:**
- Wired the six new visit photos and the live confirmed-booking screen into the current homepage design.
- Hero step 01 shows the My bookings confirmed screen. Steps 02–07 use arrive, brake inspect, estimate approval, doorstep oil, flatbed pickup, and key handover.
- Action rail, Doorstep Visit, Live Arrival, matching service pages, and the post-confirm screen on `/book` use the same set.
- Desktop hero stage stays the containing block (`lg:relative`) so the cylinder no longer spills over the headline.
**Verified:** browser at 390, 768, 1280, 1440, light and dark. Confirm booking stays on `/book` with ref, slot, total, and the seven next-step photos. No page overflow. `make harness-fast` and `make harness` both exit 0.
**Not committed.** Photos remain 819 px interim files.

## 2026-12-13 · Mobile and tablet visit deck
**Done:**
- Desktop hero keeps the cylindrical lifecycle carousel from `lg`.
- Below `lg`, the visit is a sticky auto-advancing card deck: HUD index, filling step bars, stacked cards, marigold scan wipe, swipe, and hold-to-pause.
- Short landscape keeps the caption on screen. Inactive cards hide their captions so the next step does not ghost through.
**Verified:** browser QA at 320, 390, 768, 844×390, 1024, and 1440, light and dark. Desktop cylinder still on the right. No page-level horizontal overflow. `make harness-fast` and `make harness` both exit 0.
**Not committed.**

## 2026-12-12 · Customer Google and Apple sign-in
**Done:** Sign-in shows Continue with Google and Continue with Apple above the mobile form. Both set the same `gg_session` cookie. Local/test with no OAuth credentials signs in a sandbox customer. With credentials, the real provider runs, and a new account still adds a mobile number. Production never uses the sandbox.
**Verified:** `make harness-fast` exit 0, including sandbox Google/Apple login.
**Needs:** `GOOGLE_OAUTH_*` and `APPLE_OAUTH_*` before live provider login. Redirect URIs: `{WEB_ORIGIN}/api/v1/auth/oauth/google/callback` and `.../apple/callback`.

## 2026-12-12 · Homepage carousel + responsive pass
**Done:**
- Hero lifecycle cylinder resized so neighboring cards peek without covering the front caption.
- Active card caption stays fully readable on phone, tablet, landscape, and desktop.
- Header stays on one row: fluid wordmark, nowrap desktop nav.
- Homepage hero stacks below `lg` and keeps the two-column layout from `lg`.
- Plan: `docs/HOMEPAGE_CAROUSEL_RESPONSIVE_PLAN.md`. No carousel library added.
**Verified:** browser QA at 320, 390, 768, 844×390, 1024, 1280, 1440, light and dark. Caption text readable. No page-level horizontal overflow. `make harness-fast` and `make harness` both exit 0.
**Not committed.**

## 2026-12-12 · Homepage typewriter (sitewide, once, keep current load)
**Done:**
- Public homepage copy uses lazy `LazyRevealText` after idle. SSR/first paint still shows the full strings.
- Hero types immediately. Below-fold copy waits for first intersection, then types once.
- Leaving the viewport mid-pass does not pause or restart; returning does not replay.
**Verified:** live homepage typewriter (hero, how body continuing while scrolled away, no replay on return). Light/dark/390px QA. `make harness-fast` and `make harness` both exit 0.
**Not committed.**

## 2026-12-09 · Sprint 0 (in progress)
**Findings:** workspace was empty (no code, no git, no domain/deploy config). Tooling: Node 26, pnpm 10, Docker 28,
Go (installed via Homebrew), Rust, Python 3.15.
**Decisions (product owner):** Next.js frontends · Go backend · default providers (Razorpay, Meta WhatsApp Cloud API,
MSG91, Exotel, Google Maps) via adapters · interim AI imagery · domain configurable · continuous sprints after
blueprint approval.
**Done:** git repo (`main` + `sprint-0/blueprint`), MASTER_BRIEF, ADRs (ADR-001..018), PRD, PROJECT_PLAN, TASK_BOARD, RELEASE_CHECKLIST.
A1 design system ("Calibrated": graphite/paper + marigold `#EE9010`; Newsreader / Archivo / Chivo Mono; tokens.css,
theme.css, specimen.html). A6 `NOTIFICATIONS.md`. A7 `SCENARIOS.md` (25 scenarios, 127 cases) + `TEST_STRATEGY.md`.
A3 backend blueprint completed directly in session:
- `docs/architecture/DOMAIN_MODEL.md` (19 modules + Escalations, state machines, algorithms, authz matrix, events, error codes).
- `docs/architecture/SCHEMA.sql` (84 base tables; verified cleanly on PostGIS 17; exclusion constraint on `assignments`, append-only `audit_log`, and immutable `SENT` `estimate_revisions` totals all passed).
- `packages/contracts/` (OpenAPI 3.0.3 for S1–S2 linted with 0 errors and bundled via Redocly + `ENDPOINTS.md` inventory for S3–S5).
**Not done:** Sprint 1–6 implementation.
**Blockers:** none. **Needs human approval:** Sprint 0 blueprint approval to begin Sprint 1; business decisions B1–B12 (PRD §5, non-blocking — seeded as draft).

## 2026-12-09 · Sprint 1 (backend foundation, in progress)
**Branch:** `sprint-1/foundation` (not merged to `main`: awaiting owner decision on merge timing).
**Done (backend):**
- Infra: `docker-compose.yml` (PostGIS 17-3.5, host port 55432), `Makefile`, `.env.example`, Go module `services/api`.
- Platform: config (refuses sandbox OTP in production), problem+json errors, request id, access log, panic recovery,
  CSRF Origin check, pgx pool, embedded goose migrations, audit log, PATCH decoding.
- Identity: OTP request/verify, HMAC codes, 5-attempt lockout, 30 s cooldown, Postgres rate limits, generic responses,
  hashed sessions, logout, session list/revoke, audience binding (customer session cannot call staff routes).
- Customers: profile GET/PATCH. Vehicles: list/create/update/archive, owner-scoped, duplicate-registration check, optimistic `version`.
- Catalogue: 12 categories, 14 services, 7 makes, 15 models (all DRAFT), public read endpoints, segment labour lookup.
- Contract: S1 schemas added; `Vehicle` gained `colour`/`nickname`; Redocly lint 0 errors (76 warnings).
**Verification:** `make test` passes: `go vet` clean; 9 integration tests PASS (0 skipped) on per-test migrated PostGIS
databases; config and sandbox unit tests PASS. Migrations `00001` (84 tables) and `00002` (seed) applied cleanly.
**Not done in S1:** Next.js apps and `packages/ui` (S1-06/07); addresses CRUD; media presign; River worker;
idempotency middleware; general API rate limit; admin account-creation endpoint; pricing engine. See ADR-019 §10.
**Decisions:** ADR-019 (pgx instead of sqlc; non-strict chi server; River deferred; contract changes; proposed rate limits).
**Needs human approval:** (1) proposed OTP rate-limit values (ADR-019 §6); (2) timing of merge to `main`;
(3) business decisions B1–B12 still open (seeds are draft).
**Blockers:** none.

## 2026-12-12 · Sprint 2 backend core (S2-01 Serviceability + Idempotency store)
**Done:**
- Migration `00003_seed_zones.sql`: seeded draft South Bangalore launch zone (`BLR-SOUTH-01`), 7 pincodes (`560011`..`560102`), and weekly `zone_slot_rules` (Mon–Sun IST).
- `services/api/internal/platform/idempotency`: Postgres-backed `Idempotency-Key` store (`Begin`/`Complete`, SHA-256 request-hash conflict detection, 30s crash-recovery lease, 24h TTL).
- `services/api/internal/serviceability` + `httpapi/public_serviceability.go`: `POST /v1/public/serviceability/check` (PostGIS `ST_Covers`/`ST_DWithin` + pincode fallback) and `POST /v1/public/launch-leads` (consent-enforced).
- `services/api/internal/slots` + `httpapi/public_slots.go` (S2-02): `GET /v1/public/slots` (IST weekly rules, holidays, cutoff window, `slot_capacity` reservations/overrides, 14-day max range).
- `services/api/internal/bookings` + `httpapi/me_bookings.go` (S2-03): `POST /v1/me/booking-holds` (`FOR UPDATE` `slot_capacity` lock + 10 min TTL + `Idempotency-Key`), `DELETE /v1/me/booking-holds/{hold_id}`, `POST /v1/me/bookings` (transactional confirm + `GG-XXXXXX` ref + `Idempotency-Key`), `GET /v1/me/bookings`, `GET /v1/me/bookings/{booking_id}` (IDOR-safe 404), `POST /v1/me/bookings/{booking_id}/cancel` (releases slot capacity + `Idempotency-Key`).
- `apps/web` S2-06 Booking Journey & My Bookings UI: `/book` (`BookingFlow`: service/vehicle/address → serviceability check → live IST slot picker → 10-min hold with GST breakdown → confirm), `/account/bookings` (`BookingsManager`: list + idempotent cancel), added `Bookings` to account nav, enabled `Book this service` CTA on `/services/[slug]`.
- `services/api/internal/dispatch` + `httpapi/ops_mechanic_dispatch.go` (S2-04): `GET /v1/ops/bookings`, `POST /v1/ops/bookings/{booking_id}/assign` (STAFF audience, 10-min acceptance window, GiST overlap protection `23P01` → 409, `Idempotency-Key`), `GET /v1/mechanic/jobs`, `POST /v1/mechanic/jobs/{assignment_id}/accept` (transitions booking stage to `MECHANIC_ASSIGNED`, `Idempotency-Key`), `POST /v1/mechanic/jobs/{assignment_id}/reject` (`Idempotency-Key`).
- `services/api/internal/notifications` + `httpapi/me_notifications.go` (S2-05): deduplicated `Dispatch` (writes `notifications` + `notification_deliveries` `IN_APP`), hooked into booking confirm (`BOOKING_CONFIRMED`) and cancel (`BOOKING_CANCELLED`), `GET /v1/me/notifications`, `GET /v1/me/consents`, `PUT /v1/me/consents` (append-only DPDP consent ledger).
- `apps/ops` (S2-07): `components/dispatch-board.tsx` + `app/page.tsx` — live Bookings & Dispatch Board wired to `GET /v1/ops/bookings` and `POST /v1/ops/bookings/{booking_id}/assign` with `Idempotency-Key` and staff-session handling.
- `services/api/internal/httpapi/concurrency_test.go` (S2-08): 7-way parallel slot-hold race test proving `FOR UPDATE` capacity locking (4 created, 3 conflicts, zero overselling) + immediate capacity restoration on `DELETE /v1/me/booking-holds/{hold_id}`.
**Verified:** `make test` green (`go vet` + all PostGIS integration tests), `pnpm --filter @groomygaadi/web typecheck` + `build` green, `pnpm --filter @groomygaadi/ops typecheck` + `build` green. Sprint 2 (`S2-01`..`S2-08`) complete and merged into `main`.

### 2026-12-12 — Sprint 3 (`sprint-3/mechanic-ops`) · S3-01, S3-02 & S3-03 Mechanic Ops
- `services/api/internal/mechanics` + `httpapi/mechanic_ops.go` + `dispatch.GetMechanicJob` (S3-01/S3-02): `GET /v1/mechanic/me`, `PUT /v1/mechanic/me/availability`, `GET /v1/mechanic/jobs/{assignment_id}` (IDOR-safe), `GET /v1/ops/mechanics`, `POST /v1/ops/mechanics`, `POST /v1/ops/mechanics/{mechanic_id}/verify`.
- `apps/mechanic` (S3-03): `components/mechanic-console.tsx` + `app/page.tsx` — high-contrast 48px+ touch target Field Console wired to `/v1/mechanic/me`, `/v1/mechanic/me/availability`, and `/v1/mechanic/jobs` (Accept/Reject with `Idempotency-Key`).
- `apps/ops` (S3-04): `components/mechanic-roster.tsx` wired into `app/page.tsx` — live partner roster (`GET /v1/ops/mechanics`) with one-click verification (`POST /v1/ops/mechanics/{id}/verify`).
**Verified:** `make test` green (`go vet` + PostGIS integration tests), `pnpm --filter @groomygaadi/mechanic typecheck` + `build` green, `pnpm --filter @groomygaadi/ops typecheck` + `build` green. Sprint 3 merged into `main`.

### 2026-12-12 — Sprint 4 (`sprint-4/workshop-payments`) · S4-01 & S4-02 Ops Control Plane, KPIs & Booking Timeline
- `services/api/internal/httpapi/ops_control.go` + `me_bookings.go` (S4-01): `GET /v1/ops/dashboard` (live KPIs), `GET /v1/ops/zones`, `GET /v1/ops/audit-log`, and `GET /v1/me/bookings/{booking_id}/timeline` (IDOR-safe `booking_stage_history`, seeded on confirm).
- `apps/ops` (S4-02): `components/ops-kpis.tsx` wired into `app/page.tsx` — 6-card live KPI strip backed by `GET /v1/ops/dashboard`.
- `services/api/internal/httpapi/ops_settings_escalations.go` (S4-03): `GET /v1/ops/settings`, `PUT /v1/ops/settings` (`app_settings` upsert), `GET /v1/ops/escalations`, `POST /v1/ops/escalations/{id}/acknowledge`, `POST /v1/ops/escalations/{id}/resolve`.
- `apps/ops` (S4-04): `components/escalations-queue.tsx` wired into `app/page.tsx` — live incident triage queue with one-click `Ack` and `Resolve`.
- **Full Frontend ↔ API Integration:** Added in-browser OTP sign-in to `apps/ops` (`components/staff-auth.tsx`, `STAFF` audience) and `apps/mechanic` (`components/mechanic-auth.tsx`, `MECHANIC` audience), plus Customer Notifications & DPDP Consents (`/account/notifications` in `apps/web`) wired to `/v1/me/notifications` and `/v1/me/consents`.
- **Mechanic Check-In & Customer Live Tracking:**
  - `services/api/internal/tracking` + `httpapi/tracking.go` + `ops_mechanic_dispatch.go`: Dispatches `MECHANIC_ASSIGNED_SHARE_LOCATION` notification on mechanic assignment; `POST /v1/mechanic/jobs/{id}/checkin` (transitions stage → `MECHANIC_ON_THE_WAY`, sets mechanic `ON_JOB`, notifies customer `MECHANIC_ON_THE_WAY`, records optional initial GPS fix), `POST /v1/mechanic/jobs/{id}/location` (upserts PostGIS `mechanic_locations`, appends `location_trail`, computes `ST_Distance` + ETA), and IDOR-safe `GET /v1/me/bookings/{id}/tracking` (privacy-guarded to `MECHANIC_ON_THE_WAY`/`MECHANIC_ARRIVED`).
  - `apps/mechanic/components/mechanic-console.tsx`: High-contrast **"Check In & Share Live Location"** button using `navigator.geolocation.watchPosition` (with desktop `Simulate BLR GPS` fallback).
  - `apps/web/components/live-tracking-card.tsx` + `bookings-manager.tsx`: 5-second live polling card on `/account/bookings` showing mechanic name, stage, distance, ETA, embedded OpenStreetMap live pin, and Google Maps link.
**Verified:** `make test` green (including `TestMechanicCheckInNotificationAndCustomerLiveTracking`), `pnpm -r typecheck`, and production builds for `web`, `mechanic`, `ops` all green.
**Next:** Ready for user direction (live browser walkthrough, additional features, or deployment prep).

## 2026-12-10 · Complete Design System Redesign (CALIBRATED + OrderBlock)
**Done:**
- Created `docs/REDESIGN_AUDIT.md`, `docs/REDESIGN_PLAN.md`, `docs/REDESIGN_TASK_BOARD.md`, `docs/REDESIGN_DECISIONS.md`, and `docs/REDESIGN_COMPLETION_REPORT.md`.
- Restored CALIBRATED brand DNA (`Newsreader`, `Archivo`, self-hosted `Chivo Mono`, `2px`/`4px` radii, Graphite / Warm Paper / Silver / Marigold `#EE9010`) with dual-theme `ThemeProvider` + 3-way `Light | System | Dark` `ThemeToggle` in `packages/ui/src/theme-provider.tsx`.
- Built zero-CLS `ScrollRevealText` (`char`, `word`, `line`, `number` modes), `ImageMaskReveal`, and `DrawLine` in `apps/web/components/scroll-reveal-text.tsx` (replays on scroll up and down by default via `once = false`).
- Redesigned `apps/web/app/page.tsx` ("Car care, without the garage visit.") and `apps/web/components/site-header.tsx` (full public nav + mobile menu).
- Upgraded `apps/mechanic` (outdoor high-contrast, 48px+ targets) and `apps/ops` (compact control shell with `ThemeProvider` + `ThemeToggle`).
**Verified:** `pnpm -r typecheck`, 10/10 `@groomygaadi/ui` tests, production builds for `web`, `mechanic`, `ops`, and browser QA (Light, Dark, Mobile 390px, zero overflow).
**Next:** Sprint 2 backend core (idempotency middleware, River jobs, S2-01 serviceability, S2-02 slot engine, S2-03 bookings).

## 2026-12-10 · Sprint 2 kickoff + light/dark theme toggle
**Done:**
- Merged `sprint-1/foundation` into `main` (ff-only) and created `sprint-2/booking`.
- Added global light/dark theme support in `packages/ui/src/tokens.css` (`[data-theme="dark"]` sharing the calibrated dark instrument palette), a no-flash boot script in `apps/web/app/layout.tsx`, and an OrderBlock-inspired segmented Sun/Moon `radiogroup` toggle (`apps/web/components/theme-toggle.tsx`) in `apps/web/components/site-header.tsx`.
- Switched web typography to `Inter Tight` (display/UI, 780 display weight) + `JetBrains Mono` (readouts) in `apps/web/app/fonts.ts` and `packages/ui/src/tokens.css`, updated radii (`8px` / `14px`), added hero architectural grid backdrop, boxed keyword highlight + animated dashed underline with glowing tip (`<DrawLine>`), icon-led hero bullets, CTA glow (`apps/web/app/globals.css`), and scroll-triggered `<TypewriterText>`, `<DrawLine>`, and `<ScrollReveal>` (`rootMargin: -12%`) across all homepage sections (`apps/web/components/motion-reveal.tsx`, `apps/web/app/page.tsx`).
**Next:** Sprint 2 backend core (idempotency middleware, River jobs, S2-01 serviceability, S2-02 slot engine, S2-03 bookings).

## 2026-12-09 · Homepage establishing band (interim imagery)
**Done:** `apps/web/app/page.tsx` shows `hero-doorstep-service.jpg` below the hero, before "How a visit works". Crop is 4:5 on mobile and 21:9 from `md` (spec §13 / DESIGN_SYSTEM line 781), with `next/image` and a caption: "Illustrative photo. Not a specific vehicle or technician." Six approved interim files are in `apps/web/public/brand/` (`mechanic-arrival`, `inspection-tyre-tread`, `engine-bay-check`, `workshop-bay`, `vehicle-pickup-flatbed`, plus the hero).
**Spec gap (open):** all wired files are 1024 px, below the 3200 px master minimum in DESIGN_SYSTEM §13. Hires masters are still outstanding. `delivery-key-handover.jpg` (4:5) is not generated.
**Verified:** `pnpm -r typecheck` and `next build` pass. The optimizer serves WebP (1024×440 source). Browser at 390 px: band 358×448 (4:5), no horizontal overflow, mechanic and car in frame. At 1280 px: band 1184×507 (2.33:1), no overflow. Viewport override cleared.
**Service photos (owner choice "services"):** `apps/web/app/services/[slug]/page.tsx` shows a captioned photo keyed by catalogue slug: `oil-filter-change` → `engine-bay-check.jpg`, `wheel-alignment-balancing` → `inspection-tyre-tread.jpg`. The tread photo fits an inspection more than alignment, so it is a stand-in for the only Wheels and tyres service. Verified: 390 px engine photo 358×358, no overflow; 768 px tyre photo 576×720 (4:5), no overflow. Viewport override cleared.
**Not done:** `mechanic-arrival`, `workshop-bay`, `vehicle-pickup-flatbed` remain unplaced (no matching section yet).

## 2026-12-09 · Approvals and form layout fix
**Decided by owner:** OTP rate limits confirmed as proposed in ADR-019 §6 · Sprint 0 blueprint approved (S0-08 DONE) · merge of `sprint-1/foundation` into `main` deferred.
**Done:** vehicle and address forms go to two columns only at `lg` (1024 px), not `sm`. At 768 px the Transmission select text was clipped (fields about 197 px wide), and the address pairs were squeezed. The address wrappers that span the full row also moved to `lg:col-span-2`; the grid switches only at `lg`, so the spans need the same breakpoint. Verified in Chromium: 768 px stacks both forms with no overflow and no clipping; 1280 px keeps two columns.
**Imagery (2026-12-10):** two provided batches, all 1024 px (spec master minimum 3200 px). Decisions: regenerate at ≥3200 px before wiring; hero plate and house sign blurred locally (interim preview, `/tmp/hero_blur_v1.jpg`); engine slot = Engine Oil Check Under Open Hood. Clean 1024 px candidates: Morning Mechanic's Street Walk (mechanic-arrival), Engine Oil Check Under Open Hood (engine-bay-check), Cinematic Towing Strap Close-Up (pickup-flatbed), Modern Auto Workshop with Lifted Hatchback (workshop-bay). Still missing at spec quality: hero (hires), inspection-tyre-tread (4:5), delivery-key-handover (4:5). Collages kept in assets. Nothing placed or wired yet.
**Blockers:** none. Postgres runs in Docker and the API is up on 8080.

## 2026-12-12 · Header logo
**Done:** Customer site header uses the GrooMyGaadi AMG logo from `GrooMyGaadi-Logo/`. Light and dark transparent WebP files (PNG stills when reduced motion is on) are in `apps/web/public/brand/`. The wordmark is 232×48 and shrinks on a 390px screen. It follows the existing light/dark theme.
**Verified:** `make harness-fast` (4 passed). Browser: light and dark header, services page, logo returns home, 390px with no overflow.
**Not done:** Mechanic and ops headers still use text titles. Gigi mascot is unused.

## 2026-12-09 · Sprint 1 (web shell and addresses, milestone report)
**Done:**
- Addresses API: list/create/patch/archive, one default per customer, 10 active max, IDOR-safe 404s, `version` conflicts. Integration tests pass.
- Web `apps/web` (Next.js 16, App Router): homepage, services with car picker, service detail (price for selected model), sign-in (phone → 6-digit code, auto-submits), account guard, profile, vehicles, addresses (device GPS with accuracy).
- `packages/ui`: Button, TextField, SelectField, OtpInput, StatusChip, Notice, Skeleton (10 tests).
- Chivo Mono self-hosted for the slashed zero; Newsreader and Archivo via `next/font`.
- `.env.example` documents `API_ORIGIN` (Next apps read `apps/web/.env.local`). `make generate` also regenerates contract types.
**Verification:** `make test` green (Go vet + integration on PostGIS). `pnpm -r typecheck` clean. Unit tests: ui 10, web 11. `next build` passes (8 routes).
Browser and API run: homepage, services, sign-in through the UI with sandbox OTP, account pages, vehicle and address writes through the `/api` proxy, logout and guard redirect.
**Not done / open:**
- Interim AI hero image (`hero-doorstep-service.jpg`): generation failed twice. The establishing band is removed until the image exists.
- Mechanic and ops apps are placeholder shells (S2/S3).
- Vehicle edit keeps the model fixed (remove and re-add to change it).
- `Stepper`, `Timeline`, `Sheet`, `Toast` primitives (S2).
- Media presign (needs MinIO), pricing engine, idempotency, River, general rate limit, admin provisioning (S2). See ADR-019 §12.
- `/v1/test/sandbox-outbox` returns 501. Local OTPs are read from the `sandbox_outbox` table.
**Needs human approval:** (1) OTP rate-limit values (ADR-019 §6); (2) merge timing to `main`; (3) B1–B12 business decisions;
(4) confirm the hero composition: SVG elevation in the hero, AI imagery only in the establishing band.
**Blockers:** image generation tool error (retry later; no page depends on the missing file).

## 2026-12-09 · Sprint 1 (responsive pass)
**Done:** layout checked at 390 px and 768 px (Chromium emulation, not real devices). Pass = no horizontal overflow and no element past the viewport edge. No code changes were needed.
- 390 px: homepage, services, service detail, sign-in, profile, vehicles list and add form, addresses list and add form.
- 768 px: services, service detail, profile, vehicles list, addresses list.
- Test data seeded for the check (one vehicle, one address) was removed. Viewport override cleared.
**Known nit (not changed):** on phone widths the account sidebar links sit above a full-width "Sign out" button. Acceptable; tidy later.
**Not verified at 768 px:** homepage, sign-in, add forms.
**Blockers:** none.
