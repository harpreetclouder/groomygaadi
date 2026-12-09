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
