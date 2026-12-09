# GroomyGaadi — Task Board

Flow: BACKLOG → READY → IN_PROGRESS → REVIEW → TESTING → DONE. Owner = single accountable agent.

## Sprint 0 — Discovery & architecture
| ID | Task | Owner | Status | Depends | Acceptance |
|---|---|---|---|---|---|
| S0-01 | Inspect repo & tooling | A0 | DONE | — | Findings recorded in WORK_PROGRESS |
| S0-02 | ADRs, PRD, plan, board, release checklist | A0 | REVIEW | S0-01 | Docs exist; owner approval |
| S0-03 | Domain model, state machines, DB schema design | A3 | REVIEW | S0-02 | `docs/architecture/DOMAIN_MODEL.md` + `SCHEMA.sql` applies cleanly on PostGIS; constraints tested |
| S0-04 | OpenAPI v1 contract (S1–S2 full + inventory) | A3 | REVIEW | S0-03 | `packages/contracts/openapi/` lints clean with redocly; `ENDPOINTS.md` inventory |
| S0-05 | Design system spec + tokens | A1 | REVIEW | S0-02 | `docs/design/DESIGN_SYSTEM.md` + `packages/ui/src/tokens.css` (colour, type, space, grid, motion, breakpoints, status) |
| S0-06 | Notification architecture & event matrix | A6 | REVIEW | S0-02 | `docs/architecture/NOTIFICATIONS.md`: event→recipient→channel→template matrix, reminder rules, retry/DLQ, consent, adapter interfaces |
| S0-07 | Scenario matrix (25 bottlenecks) + test strategy | A7 | REVIEW | S0-02 | `docs/qa/SCENARIOS.md`, `docs/qa/TEST_STRATEGY.md` |
| S0-08 | Blueprint review & owner approval | A0 | DONE | S0-03..07 | Product owner approved on 2026-12-09 |

## Sprint 1 — Foundation
| ID | Task | Owner | Status | Depends |
|---|---|---|---|---|
| S1-01 | Monorepo scaffold (pnpm, 3 Next apps, packages, Go module, docker compose, Makefile/scripts, .env.example) | A0 | REVIEW | S0-08 | Install, typecheck, build pass. `mechanic`/`ops` are placeholder shells (S2/S3) |
| S1-02 | Go platform: config, logging, db pool, goose, errors (problem+json), request id, CSRF, audit | A3 | IN_PROGRESS | S1-01 | Done. Deferred per ADR-019: sqlc (§1), River (§3), idempotency, general rate limit |
| S1-03 | Identity: OTP (sandbox adapter), sessions, audience binding, logout, session list/revoke | A3 | REVIEW | S1-02 | Integration tests pass. Staff/mechanic provisioning deferred to S2 (ADR-019 §10). Rate-limit values await owner |
| S1-04 | Customers (profile, addresses), Vehicles (make/model catalogue), media upload (presign/complete) | A3 | IN_PROGRESS | S1-03 | Profile, vehicles, addresses done. Media presign not built (needs MinIO, ADR-013) |
| S1-05 | Service catalogue + pricing engine + seed (12 categories, DRAFT prices) | A3 | IN_PROGRESS | S1-02 | Catalogue and seed done (all DRAFT). Pricing engine deferred (ADR-019 §10) |
| S1-06 | `packages/ui` implementation (tokens, Tailwind theme, primitives) | A1 | IN_PROGRESS | S0-05, S1-01 | Done: Button, TextField, SelectField, OtpInput, StatusChip, Notice, Skeleton (10 tests). Pending: Stepper, Timeline, Sheet, Toast (S2) |
| S1-07 | Web: homepage, catalogue, service detail, login/OTP, profile, addresses, vehicles | A2 | REVIEW | S1-03..06 | All routes build and were smoke-tested in the browser and through the API. Responsive check passed at 390 px and 768 px (no overflow). Homepage establishing band wired with the interim 1024 px hero (4:5 mobile / 21:9 desktop, verified at 390 and 1280 px). Interim photos also on `oil-filter-change` and `wheel-alignment-balancing` (verified at 390 and 768 px). Open: hires masters ≥3200 px (DESIGN_SYSTEM §13) and `delivery-key-handover.jpg` |
| S1-08 | Backend integration tests (auth, RBAC, vehicles, catalogue, addresses) + test harness | A7 | REVIEW | S1-02 | `make test` green. Addresses tests added |

## Sprint 2 — Booking & scheduling
S2-01 Serviceability zones + check API (A3) · S2-02 Slot engine (rules, holidays, cut-off, capacity, mechanic
windows, travel buffer) (A3) · S2-03 Hold/confirm/reschedule/cancel with locks + idempotency (A3) · S2-04 Dispatch:
suggestions, assign/reassign, acceptance window, expiry job (A3) · S2-05 Notification engine core: events→
notifications, templates, deliveries, sandbox+MSG91+Meta WA+Exotel adapters, reminders, retries, DLQ (A6) ·
S2-06 Web booking journey (12 steps) + my bookings (A2) · S2-07 Ops: bookings board, dispatch, zones, slot rules (A5) ·
S2-08 Concurrency & reminder tests (A7).

## Sprint 3 — Mechanic operations & transparency
S3-01 Mechanic PWA shell, login, offline outbox (A4) · S3-02 Job lifecycle API & state machine (A3) · S3-03 Realtime
gateway + location ingestion + tracking API (A3) · S3-04 Inspections & checklists + media (A4 backend, A3 review) ·
S3-05 Estimates, revisions, line approvals, safety override (A3) · S3-06 Customer tracking + estimate approval UI (A2) ·
S3-07 Mechanic job UI end-to-end (A4) · S3-08 Notification flows for job stages (A6) · S3-09 E2E T2–T4 (A7).

## Sprint 4 — Workshop & payment
S4-01 Workshop module: transfer, pickup, handover, intake, job cards, technician tasks, QC, dispatch, delivery (A5
backend, A3 review) · S4-02 Ops workshop UI (A5) · S4-03 Mechanic transfer/handover UI (A4) · S4-04 Payments:
Razorpay adapter, orders, checkout verify, webhooks, dedupe, reconciliation job, payment links, cash (A3) ·
S4-05 GST invoices + receipts (A3) · S4-06 Customer payment & invoice UI (A2) · S4-07 E2E T5, T6, T9 (A7).

## Sprint 5 — Trust & retention
S5-01 Warranty policies, activation, claims (A3) · S5-02 Service history & vehicle records (A3/A2) · S5-03 Feedback &
ratings (A3/A2) · S5-04 Support tickets (A5) · S5-05 Analytics KPIs (A5) · S5-06 Remaining notification flows +
feedback/warranty messages (A6) · S5-07 E2E T7, T8, T10 (A7).

## Sprint 6 — Launch readiness
S6-01 Security review (authz matrix, uploads, webhooks, rate limits, headers) (A7) · S6-02 Load test (slots,
booking confirm, realtime) (A7) · S6-03 Full E2E suite green (A7) · S6-04 Deployment assets & docs (A0) ·
S6-05 Backup/restore runbook (A0) · S6-06 Monitoring & alerting (A0) · S6-07 Onboarding guides (admin, mechanic),
support workflow, launch checklist (A0/A5) · S6-08 Final implementation matrix (A0).
