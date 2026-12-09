# GroomyGaadi — Project Plan

## Team (agents) and ownership
| Agent | Role | Owns (write access) |
|---|---|---|
| A0 | Product owner / Scrum master / integrator | root docs, `packages/config`, `infra/`, git commits & merges, `services/api/internal/app` wiring |
| A1 | UI/UX, brand, design system | `packages/ui`, `docs/design/`, `apps/web/public/brand` assets |
| A2 | Customer frontend | `apps/web` (except `public/brand`) |
| A3 | Backend & domain | `services/api` (all modules except those below), `packages/contracts`, `db/migrations` |
| A4 | Mechanic app | `apps/mechanic`; backend modules `inspections` (with A3 review) |
| A5 | Ops & workshop | `apps/ops`; backend modules `workshop`, `support`, `analytics` (with A3 review) |
| A6 | Notifications | backend `notifications` module + `internal/providers/{sms,whatsapp,voice,email}`; `docs/architecture/NOTIFICATIONS.md` |
| A7 | QA, security, performance | `e2e/`, `docs/qa/`, test harnesses; may add tests anywhere, may not change production code without owner |

Contract changes (`packages/contracts/openapi/**`) and new migrations outside an agent's module go through A3, approved by A0.

## Working agreement
1. Task flow: BACKLOG → READY → IN_PROGRESS → REVIEW → TESTING → DONE (`TASK_BOARD.md`). DONE needs all
   acceptance criteria met + tests green.
2. Each agent ends with a report: changed files, tests run (command + result), blockers, contract change requests,
   business decisions needed, status per task.
3. A0 reviews diffs, runs tests, commits on `sprint-N/<topic>`, merges to `main` at sprint end.
4. No fake integrations, no secrets, no weakened tests (ADR-012, ADR-015).

## Sprint plan (milestones, not deadlines)
| Sprint | Goal / deliverable | Agents |
|---|---|---|
| S0 | Approved blueprint: ADRs, PRD, domain model, OpenAPI v1, design system + tokens, notification design, scenario matrix, test strategy | A0, A1, A3, A6, A7 |
| S1 | Foundation: monorepo scaffold, docker infra, Go skeleton (config, db, migrations, auth, RBAC, audit, idempotency, River), catalogue/vehicles/profile APIs, design system package, web shell + auth + vehicles + catalogue | A0, A1, A2, A3, A7 |
| S2 | Booking: serviceability, slot engine, holds, confirm, reschedule/cancel, dispatch & assignment, booking notifications + reminders | A2, A3, A5, A6, A7 |
| S3 | Mechanic ops: mechanic PWA, job lifecycle, location tracking, realtime, inspection, media, estimates, approvals | A2, A3, A4, A6, A7 |
| S4 | Workshop & payment: transfer, pickup, intake, job cards, repair estimates, QC, delivery, Razorpay, invoices | A3, A4, A5, A2, A7 |
| S5 | Trust & retention: warranty, history, feedback, support tickets, analytics, remaining notification flows | A2, A3, A5, A6, A7 |
| S6 | Launch readiness: security review, load test, E2E suite, backups, deployment, monitoring, ops docs | A7, A0, all |

## Dependency graph
- S0 contract + domain model + tokens ⇒ everything.
- S1 Go platform (auth, RBAC, idempotency, River, audit) ⇒ all backend modules.
- S1 `packages/ui` ⇒ all three apps. S1 web shell ⇒ S2 booking UI.
- S2 bookings + assignments ⇒ S3 mechanic app & tracking ⇒ S4 workshop & payment ⇒ S5 warranty/history.
- A6 notifications engine (S2) ⇒ every later notification flow.

## Reporting
`WORK_PROGRESS.md` is updated at every milestone with: completed, remaining, owners, blockers, tests passed,
items needing human approval.
