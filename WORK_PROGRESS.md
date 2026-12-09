# GroomyGaadi — Work Progress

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
**Branch:** `sprint-1/foundation` (not merged to `main`: web shell S1-06/07 still open).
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
