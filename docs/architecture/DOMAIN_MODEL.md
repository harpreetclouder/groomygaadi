# GroomyGaadi — Domain Model (A3 · Sprint 0 · design)

Status: **PROPOSED for A0 review.** Inputs: `ARCHITECTURE_DECISIONS.md` (ADR-001…018, binding), `docs/MASTER_BRIEF.md`
(§n), `PRODUCT_REQUIREMENTS.md` (US-*, B1–B12), `docs/qa/SCENARIOS.md` (SC-nn, §27/§28), `docs/architecture/NOTIFICATIONS.md`
(N§n). `SCHEMA.sql` and OpenAPI are written in parallel by other agents and must reconcile with this document; conflicts go to A0.

Conventions (not restated): ADR-004 ids/money/time/version/guarded updates; ADR-009 errors/idempotency; ADR-017 enum values
used **verbatim**. Values introduced here are marked **NEW**. Every timer/limit/rate is draft business data (ADR-014) in
`app_settings` (key → value, version, audited) unless a dedicated policy table is named. `VERIFY:` = fact needing confirmation.
Actors: `CUST` customer · `MECH` mechanic · `DISP` dispatcher · `WM` workshop manager · `SUPP` support agent · `FIN` finance ·
`ADMIN` · `SYS` system (River job / internal) · `PROV` provider webhook.

---

## 1. Module map

### 1.1 Modules
All operations take `ctx` (carries principal, request id, clock) — omitted below. Mutations listed in ADR-009 also take
`idemKey`; `v` = expected `version`. "tx-port" = called inside the caller's transaction.

| Module | Responsibility | Owned tables | Key service operations | Emits | Consumes | Invariants |
|---|---|---|---|---|---|---|
| **Identity** | OTP login, sessions, roles, realtime tickets, authz helper | `users`, `user_roles`, `otp_challenges`, `sessions`, `auth_rate_limits`, `realtime_tickets` | `RequestOTP(phone, audience)`, `VerifyOTP(challengeID, code)`, `Logout()`, `RevokeSessions(userID, keepCurrent)`, `CreateStaffUser(phone, roles)`, `SetUserActive(userID, active)`, `IssueRealtimeTicket()`, `Authorize(principal, action, resource)` | — (auth/security → `audit_log` only) | `mechanic.verification_changed` (SUSPENDED ⇒ revoke sessions) | one user per E.164 phone; OTP stored as HMAC only (ADR-011); MECHANIC/staff login only if admin-created and active; generic responses for unknown numbers |
| **Customers** | Customer profile, saved addresses | `customers`, `customer_addresses` | `UpdateProfile(v)`, `AddAddress(input)`, `UpdateAddress(id, v)` (new row version), `ArchiveAddress(id)` | — | — | address requires map pin (US-ID-2); edits never touch booking snapshots |
| **Vehicles** | Customer vehicles, photos, history view, next-service-due | `vehicles`, `vehicle_media` | `AddVehicle(input)`, `UpdateVehicle(id, v)`, `ArchiveVehicle(id)`, `LookupRegistration(regNo)`, `History(vehicleID)`, `SetNextServiceDue(tx, vehicleID, date, km)` (tx-port) | — | `booking.stage_changed` (completion ⇒ next-service-due) | `reg_no_normalized` unique per customer among non-archived; segment derived from `vehicle_models`, never client-chosen; archive blocked with live booking; lookup ⇒ `PROVIDER_NOT_CONFIGURED` when disabled |
| **ServiceCatalog** | Categories, services, packages, inclusions, FAQs, durations, required skills, vehicle brands/models | `service_categories`, `services`, `service_durations`, `service_inclusions`, `service_faqs`, `service_required_skills`, `package_items`, `vehicle_brands`, `vehicle_models` | `ListCatalogue(segment?)`, `GetService(id)`, `UpsertService(input, v)`, `SetServiceEnabled(id, on)`, `UpsertModel(input)`, `RequirementsFor(serviceIDs, segment) → {duration, skills, fulfilment, warrantyPolicyID}` | — | — | disabled service is unbookable but stays on old bookings; `is_draft_business_data` shown in ops; every change audited |
| **Pricing** | Price rules, parts, labour rates, GST rates, discounts, travel charges; deterministic quote engine | `price_rules`, `price_rule_lines`, `parts`, `labour_rates`, `tax_rates`, `discount_rules`, `travel_charges` | `Quote(vehicleID, serviceIDs, zoneID, discountCode?) → Quote`, `PriceLines(lines, zoneID) → PricedLines` (used by Estimates/Payments), `UpsertPriceRule(...)`, `UpsertTaxRate(...)` | — | — | integer paise; per-line rounding (§3.11); quote is pure (same inputs+rule versions ⇒ same output); rule edits never mutate snapshots |
| **Serviceability** | Zones (geofence + pincodes), service restrictions, launch-lead capture | `zones`, `zone_pincodes`, `zone_service_restrictions`, `launch_leads` | `Check(pin, pincode, serviceIDs) → {zoneID, serviceable, reasons[]}`, `CaptureLead(phone, pin, consent)`, `UpsertZone(input, v)` | `serviceability.lead_captured` **NEW** | — | pin authoritative, pincode = pre-check only (D9 draft); overlapping zones resolved by `zones.priority`; inactive zone ⇒ `NOT_SERVICEABLE` |
| **Scheduling** | Slot rules, holidays, zone slot capacity, availability calculation | `slot_rules`, `holidays`, `slot_capacity`, `capacity_overrides` | `AvailableSlots(zoneID, fromDate, toDate, serviceIDs, vehicleID)`, `JobWindow(zoneID, slotStart, serviceIDs, segment) → [from,to)`, `ReserveCapacity(tx, zoneID, slotStart)`, `ReleaseCapacity(tx, zoneID, slotStart)` | — | — | `0 ≤ reserved`; increment only when `reserved < capacity`; slot starts on the rule grid (IST); availability is advisory (ADR-005) |
| **Bookings** | Drafts, holds, bookings, price/address snapshots, stage + status machine, reschedule/cancel/address change, follow-ups | `booking_drafts`, `booking_holds`, `bookings`, `booking_lines`, `booking_addresses`, `booking_media` | `SaveDraft(input, v)`, `Hold(draftID, slotStart, idemKey)`, `ReleaseHold(holdID)`, `Confirm(holdID, quotedTotal, idemKey)`, `Reschedule(bookingID, newStart, v, idemKey)`, `CancellationQuote(bookingID)`, `Cancel(bookingID, reason, quotedFee, idemKey)`, `ChangeAddress(bookingID, address, quotedTotal, v, idemKey)`, `AdvanceStage(tx, bookingID, from, to, cause)` (tx-port), `CreateFollowUp(parentID, reason, lineRefs)`, `ExpireHold(holdID)` (job) | `booking.held`, `booking.hold_expired`, `booking.confirmed`, `booking.rescheduled`, `booking.cancelled`, `booking.address_changed`, `booking.stage_changed`, `booking.closed`, `booking.follow_up_created` | assignment lifecycle via `BookingLifecycle` port (in-tx) | ADR-005 guarantees; exactly one booking per converted hold; stage moves only along §2.1 tables; `status=CANCELLED` freezes stage; `schedule_version` bumps only on slot/location change (ADR-006); snapshots immutable |
| **Dispatch** | Assignments (reserve/offer/accept/reject/expire/release/complete), suggestions, journey & arrival, location tracking, delay/unassigned watchdogs | `assignments`, `assignment_locations`, `assignment_location_latest` | `Reserve(tx, target, kind, window, excludeIDs, prefer?)`, `Suggest(bookingID, kind)`, `Offer(assignmentID, v, idemKey)`, `Swap(assignmentID, mechanicID, v)`, `Accept(assignmentID, idemKey)`, `Reject(assignmentID, reasonCode, idemKey)`, `Withdraw(assignmentID, reasonCode, idemKey)`, `Release(tx, assignmentID, reasonCode)`, `StartJourney(assignmentID, idemKey)`, `MarkArrived(assignmentID, point?, idemKey)`, `PostLocations(assignmentID, points[])`, `ReportDelay(assignmentID, newEta)`, `ReportCustomerUnreachable(assignmentID)`; jobs `ExpireOffer`, `DetectDelays`, `WatchUnaccepted` | `assignment.reserved` **NEW**, `assignment.offered`, `assignment.accepted`, `assignment.rejected`, `assignment.expired`, `assignment.released`, `assignment.delayed`, `tracking.approach_detected`, `booking.assignment_at_risk`, `booking.customer_unreachable`, `tracking.location_updated` (realtime only) | `booking.confirmed` (auto-offer job), `mechanic.verification_changed`/`availability_changed` (release on suspension) | ADR-005 exclusion constraint; only VERIFIED, eligible mechanics; ≤ 1 live assignment per (booking, kind); RESERVED invisible to mechanics; location only per ADR-008 (§3.16) |
| **Mechanics** | Onboarding, documents, verification, skills, zone coverage, weekly schedule, time-off, availability, heartbeat | `mechanics`, `mechanic_documents`, `mechanic_skills`, `mechanic_zones`, `mechanic_schedules`, `mechanic_time_off` | `Onboard(input)` (creates user via Identity), `SubmitDocument(mediaID, docType)`, `Review(mechanicID, verdict, reason)`, `Suspend(mechanicID, reason)`, `Reactivate(mechanicID)`, `SetAvailability(state)`, `UpdateSchedule(...)`, `AddTimeOff(...)`, `Heartbeat()` (`last_seen_at`), `EligibleFor(zoneID, skills, window) → []Candidate` | `mechanic.verification_changed` **NEW**, `mechanic.availability_changed` | `assignment.accepted`/journey (ON_JOB), job submitted (AVAILABLE) | only VERIFIED + `is_active` mechanics are eligible; customers see verification badge only when VERIFIED |
| **Inspections** | Checklists, evidence (before/after/handover), doorstep job execution (work performed, QC, customer confirmation), evidence waivers | `checklist_templates`, `inspections`, `inspection_items`, `evidence_items`, `evidence_requirements`, `evidence_waivers`, `qc_results` | `StartInspection(assignmentID, idemKey)`, `RecordItem(inspectionID, item)`, `AttachEvidence(subject, mediaID, purpose)`, `SubmitInspection(inspectionID, additionalWork bool, idemKey)`, `MarkLinePerformed(lineID, performed, reason?)`, `SubmitForQC(bookingID, idemKey)`, `SubmitQC(bookingID, results, customerConfirmation, idemKey)`, `WaiveEvidence(bookingID, stage, reason)` | `inspection.submitted`, `booking.evidence_waived` | — | submitted inspection immutable; stage advance requires evidence minimums or a waiver (§2.1); only the ACCEPTED assignee writes |
| **Estimates** | Estimates, immutable revisions, line decisions, clarification loop, expiry, safety override | `estimates`, `estimate_revisions`, `estimate_lines`, `estimate_decisions`, `estimate_messages`, `safety_overrides` | `CreateDraft(bookingID, kind)`, `UpsertLines(revisionID, lines, v)`, `Send(revisionID, idemKey)`, `Decide(revisionID, lineDecisions, safetyAck, idemKey)`, `RequestClarification(revisionID, question, idemKey)`, `Answer(revisionID, message)`, `Revise(estimateID) → draft`, `RequestSafetyOverride(lineIDs, reason, idemKey)`, `DecideSafetyOverride(overrideID, approve, reason)`, `ApprovedLines(bookingID)`; job `ExpireRevision` | `estimate.sent`, `estimate.revised`, `estimate.decided`, `estimate.expired` **NEW**, `estimate.override_requested` **NEW**, `estimate.override_decided` **NEW** | `workshop.transfer_decided` (supersede doorstep revision) | SENT/DECIDED revisions immutable; ≤ 1 SENT revision per estimate; work only on APPROVED lines; decisions append-only with actor, channel, IP, device |
| **Workshop** | Transfers, custody handovers, job cards, tasks, part allocation, workshop QC, delivery | `workshop_transfers`, `vehicle_handovers`, `job_cards`, `job_card_tasks`, `job_card_parts`, `workshop_qc_checks` | `RequestTransfer(bookingID, reason, idemKey)`, `DecideTransfer(transferID, approve, idemKey)`, `SchedulePickup(transferID, window, mechanicID?)`, `RecordHandover(assignmentID, condition, idemKey)`, `Intake(transferID)`, `StartDiagnostics(jobCardID)`, `AddTasksFromApproval(jobCardID)`, `StartTask/CompleteTask/BlockTask(taskID, ...)`, `HoldJobCard(id, reason, promisedReadyAt)`, `RecordQC(jobCardID, pass, items)`, `ScheduleDelivery(jobCardID, window, mechanicID?)`, `RevisePromisedReadyAt(id, at, reason)` | `workshop.transfer_requested`, `workshop.transfer_decided` **NEW**, `workshop.stage_changed`, `workshop.job_card_changed` **NEW**, `workshop.delayed` | `estimate.decided` (WORKSHOP_REPAIR ⇒ tasks) | tasks only from APPROVED lines; QC pass needs all tasks DONE; unbroken custody chain (pickup + delivery handover records) |
| **Payments** | Invoices + gapless numbering, payment orders, captures, reconciliation, cash, refunds, credit notes | `invoices`, `invoice_lines`, `invoice_counters`, `payment_orders`, `payments`, `refunds` | `IssueInvoice(bookingID)` (job), `CreateOrder(bookingID, purpose, flow, idemKey)`, `VerifyCheckout(orderID, providerPaymentID, signature, idemKey)`, `HandleWebhook(raw, headers)`, `ApplyCapture(tx, capture)` (internal), `Reconcile()` (job), `RecordCash(bookingID, amount, idemKey)`, `ConfirmCash(paymentID, v)`, `Refund(paymentID, amount, reason, idemKey)`, `IssueCreditNote(invoiceID, lines, reason)` | `payment.order_created` **NEW**, `payment.captured`, `payment.failed`, `payment.duplicate_detected`, `payment.refunded`, `invoice.issued`, `invoice.voided` **NEW** | `booking.stage_changed` (SERVICE_COMPLETED / READY_FOR_DELIVERY ⇒ invoice), `booking.cancelled` (orders/refunds) | unique `(provider, provider_payment_id)`; ≤ 1 open order per (booking, purpose); invoice lines ⊆ booked + approved lines; numbers gapless per (series, FY) |
| **Notifications** | Event→message rules, deliveries, templates, reminders, consents, provider health (A6 design, N§8) | per N§8: `notifications`, `notification_deliveries`, `notification_templates`, `scheduled_reminders`, `reminder_policies`, `communication_consents`, `notification_event_receipts`, `provider_health`, `inbound_messages`, `sandbox_outbox` | `ReminderScheduler` (N§3.4, tx-port), `HandleEvent(eventID)` (job), `RetryDelivery(deliveryID)`, `RecordConsent(...)` | `notification.escalated`, `notification.provider_circuit_opened/_closed`, `communication.consent_changed` | §5 rows with consumer N | no notification from frontend handlers; dedupe key unique; reminders guarded by `schedule_version` (N§3.3) |
| **Warranty** | Policies (versioned), warranty activation, claims | `warranty_policies`, `warranties`, `warranty_claims`, `warranty_claim_media` | `ActivateForBooking(bookingID)` (job, idempotent), `OpenClaim(warrantyID, coveredItem, description, mediaIDs, idemKey)`, `StartReview(claimID)`, `DecideClaim(claimID, approve, reason)`, `ResolveClaim(claimID, resolution, followUpBookingID?)`, `CloseClaim(claimID)`, `Void(warrantyID, reason)`; job `ExpireDue` | `warranty.activated`, `warranty.voided` **NEW**, `warranty.claim_opened`, `warranty.claim_status_changed`, `warranty.claim_resolved` | `booking.stage_changed` (→ PAYMENT_COMPLETED) | only eligible services; policy terms snapshotted on activation; ≤ 1 open claim per (warranty, covered item) |
| **Support** | Tickets, communication history, links, evidence holds, feedback, DPDP data requests | `support_tickets`, `ticket_messages`, `ticket_links`, `evidence_holds`, `booking_feedback`, `data_requests` | `OpenTicket(input)`, `AddMessage(ticketID, body, visibility)`, `AssignTicket(ticketID, agentID)`, `TransitionTicket(ticketID, to, v)`, `PlaceEvidenceHold(bookingID, reason)`, `ReleaseEvidenceHold(id)`, `SubmitFeedback(bookingID, rating, comment)`, `OpenDataRequest(kind)` | `support.ticket_opened`, `support.ticket_updated` | `warranty.claim_opened` (link), `payment.duplicate_detected` (ticket if customer-visible) | DISPUTE ticket ⇒ evidence hold; a customer sees only own tickets and `visibility=PUBLIC` messages |
| **Analytics** | KPI read models (MASTER_BRIEF §5) | `kpi_daily` (+ SQL views) | `KPIs(range, filters)`, `RefreshDaily(date)` (job) | — | `domain_events` (read), module tables (read-only) | never writes other modules' tables; IST day boundaries; sandbox/test data excluded |
| **Audit** | Append-only audit trail | `audit_log` | `Record(tx, entry)` (tx-port), `Query(filters)` | — | — | no UPDATE/DELETE grant for app role; every staff/mechanic/admin mutation + all auth events (ADR-007) |
| **Escalations** (cross-cutting) | Ops exception queue with SLA timers (SC §0.4) | `escalations` | `Open(tx, type, subject, ctx, dedupeKey) → id` (idempotent), `Acknowledge(id, v)`, `Resolve(id, note, v)`, `AutoResolve(tx, type, subject, reason)`, `CheckSLA(id)` (job) | `escalation.opened`, `escalation.acknowledged`, `escalation.sla_breached`, `escalation.resolved` | — (called by modules in-tx) | ≤ 1 OPEN/ACKNOWLEDGED escalation per `dedupe_key`; never deleted; auto-resolves when its condition clears |

**Platform packages (not domain modules)** under `services/api/internal/platform/`: `db` (pgx pool, `WithTx`, deadlock/serialization
retry ×1), `events` (`domain_events` + `Publish(tx, evt)`), `jobs` (River client, `InsertTx`), `idempotency` (`idempotency_keys`),
`authz` (principal, role checks), `media` (`media` table, presign/complete, ADR-013), `settings` (`app_settings`), `realtime`
(ticketed WS gateway, ADR-008), `webhooks` (`provider_webhook_events`, shared by Payments + Notifications per N§8.7),
`clock`, `money`, `geo`, `problem` (RFC 9457 + §6 codes). Provider adapters in `internal/providers/*` (ADR-012).

### 1.2 Package layout
```
services/api/
  cmd/api/main.go                      # GG_ROLE=api|worker|all (ADR-002)
  internal/app/wire.go                 # composition root: builds modules, injects ports, registers event consumers
  internal/platform/{db,events,jobs,idempotency,authz,media,settings,realtime,webhooks,clock,money,geo,problem}/
  internal/providers/{otp,whatsapp,voice,payments,maps,storage,email,vehiclelookup}/
  internal/modules/<module>/
    domain.go    # entities, value objects, enums, state-transition tables, pure rules (no I/O)
    service.go   # application services: authz, tx boundaries, guarded updates, events, jobs, audit
    store.go     # sqlc queries (generated code in store_gen/ or sqlc package) wrapped behind an interface
    http.go      # strict-server handlers (oapi-codegen) → service calls; problem mapping
    jobs.go      # River workers owned by the module (optional)
    ports.go     # interfaces this module needs from higher modules (optional)
```
Module directory names: `identity, customers, vehicles, catalog, pricing, serviceability, scheduling, bookings, dispatch, mechanics,
inspections, estimates, workshop, payments, notifications, warranty, support, analytics, audit, escalations`.

### 1.3 Dependency direction (imports only point down; no cycles)
```
L0  platform/*, providers/*
L1  audit, escalations, identity
L2  customers, catalog, serviceability, mechanics, notifications
L3  vehicles(→catalog), pricing(→catalog, serviceability), dispatch(→mechanics, serviceability)
L4  scheduling(→dispatch[read], mechanics, serviceability, catalog)
L5  bookings(→scheduling, dispatch, pricing, vehicles, customers, serviceability, notifications)
L6  inspections(→bookings, dispatch), estimates(→bookings, pricing)
L7  workshop(→estimates, inspections, bookings, dispatch), payments(→estimates, bookings, pricing)
L8  warranty(→bookings, catalog), support(→bookings, payments, warranty)
L9  analytics (read-only queries over any module's tables)
```
Rules:
1. A module calls a **lower** module's exported service interface (never its `store`). Same-level calls are forbidden.
2. Upward effects use either (a) a **port** declared in the lower module (`ports.go`) and implemented by the higher module
   at `internal/app/wire.go` — used when the effect must be in the **same transaction** (e.g. `dispatch.BookingLifecycle`
   implemented by bookings: `OnAssignmentAccepted/OnAssignmentLost(tx, …)`; `notifications.ContextResolver` implemented
   by `app` to read booking/mechanic facts at fire time); or (b) an **event consumer job** registered for a `domain_events`
   type (§5) — used when eventual (seconds) is acceptable (warranty activation, invoice issue, auto-offer).
3. `Publish(tx, evt)` inserts the `domain_events` row, one River job per registered consumer (unique on
   `(event_id, consumer)`), and `pg_notify('gg_realtime', {type, ids})` — NOTIFY is delivered only on commit, so realtime
   never announces a rolled-back change (ADR-006/008).
4. Import rules are enforced by an import-lint rule in CI (tool chosen in S1; `VERIFY:` depguard vs go-arch-lint).

---

## 2. State machines

Every transition uses a guarded `UPDATE … WHERE id=$1 AND state=$from AND version=$v` (ADR-004). Unknown transitions return `409 INVALID_STATE_TRANSITION`.

### 2.1 Booking stage (`bookings.stage`)
Doorstep track (`fulfilment_mode=DOORSTEP`) and Workshop track (`fulfilment_mode=WORKSHOP`, entered either directly for workshop-only services or via mid-job transfer after inspection). Cancellation sets `bookings.status=CANCELLED` and freezes `stage` at its last value.

| From | To | Actor | Guard | Side effects | Event |
|---|---|---|---|---|---|
| `BOOKING_CONFIRMED` | `MECHANIC_ASSIGNED` | MECH | `assignments.status` → `ACCEPTED` (kind=`SERVICE`) | notify customer; link assignee | `booking.stage_changed` |
| `MECHANIC_ASSIGNED` | `BOOKING_CONFIRMED` | DISP/MECH/SYS | assignment `RELEASED` (withdraw/reassign/suspend) before journey | re-reserve or open `NO_MECHANIC` escalation | `booking.stage_changed` |
| `MECHANIC_ASSIGNED` | `MECHANIC_ON_THE_WAY` | MECH | assignment `ACCEPTED`; within journey window | enable location sharing window | `booking.stage_changed` |
| `MECHANIC_ON_THE_WAY` | `MECHANIC_ARRIVED` | MECH | assignment `ACCEPTED` | stop ETA countdown; notify customer | `booking.stage_changed` |
| `MECHANIC_ARRIVED` | `VEHICLE_INSPECTION` | MECH | inspection started | auto-stop location sharing (ADR-008) | `booking.stage_changed` |
| `VEHICLE_INSPECTION` | `ESTIMATE_GENERATED` | MECH | inspection submitted with `additional_work=true` + before-evidence or waiver | draft/send estimate revision | `booking.stage_changed` |
| `VEHICLE_INSPECTION` | `SERVICE_IN_PROGRESS` | MECH | inspection submitted with `additional_work=false` + before-evidence or waiver | proceed on booked scope | `booking.stage_changed` |
| `ESTIMATE_GENERATED` | `AWAITING_APPROVAL` | MECH | estimate revision `SENT` | start approval expiry timer | `booking.stage_changed` |
| `AWAITING_APPROVAL` | `SERVICE_IN_PROGRESS` | CUST/DISP | estimate `APPROVED_ALL`, `APPROVED_PARTIAL`, `REJECTED` (proceed with booked scope only), or approved safety override | record approved lines | `booking.stage_changed` |
| `SERVICE_IN_PROGRESS` | `QUALITY_CHECK` | MECH | all approved lines marked performed + after-evidence or waiver | open QC checklist | `booking.stage_changed` |
| `QUALITY_CHECK` | `SERVICE_COMPLETED` | MECH | QC passed + customer confirmation captured (or ops override) | complete assignment; enqueue `IssueInvoice` | `booking.stage_changed` |
| `SERVICE_COMPLETED` | `PAYMENT_PENDING` | SYS | invoice issued & balance > 0 | notify customer with pay link | `booking.stage_changed` |
| `PAYMENT_PENDING` | `PAYMENT_COMPLETED` | SYS/FIN | total applied payments >= invoice total | enqueue `ActivateForBooking` warranty; set `status=CLOSED` | `booking.stage_changed` |
| `VEHICLE_INSPECTION` / `AWAITING_APPROVAL` / `BOOKING_CONFIRMED` | `PICKUP_SCHEDULED` | DISP/WM | workshop transfer `CUSTOMER_APPROVED` (or workshop-only service) + pickup assignment reserved | set `fulfilment_mode=WORKSHOP`; supersede doorstep estimate | `workshop.stage_changed` |
| `PICKUP_SCHEDULED` | `VEHICLE_PICKED_UP` | MECH | pickup handover condition + photos recorded | enable pickup location sharing | `workshop.stage_changed` |
| `VEHICLE_PICKED_UP` | `VEHICLE_AT_WORKSHOP` | WM | workshop intake recorded | stop pickup location sharing; open `job_card` | `workshop.stage_changed` |
| `VEHICLE_AT_WORKSHOP` | `DIAGNOSTICS_IN_PROGRESS` | WM | diagnostics started on job card | — | `workshop.stage_changed` |
| `DIAGNOSTICS_IN_PROGRESS` | `REPAIR_ESTIMATE_READY` | WM | workshop estimate revision `SENT` | start approval timer | `workshop.stage_changed` |
| `REPAIR_ESTIMATE_READY` | `REPAIR_APPROVED` | CUST | estimate `APPROVED_ALL` or `APPROVED_PARTIAL` | create `job_card_tasks` from approved lines | `workshop.stage_changed` |
| `REPAIR_APPROVED` | `REPAIR_IN_PROGRESS` | WM | first task started | — | `workshop.stage_changed` |
| `REPAIR_IN_PROGRESS` | `QUALITY_INSPECTION` | WM | all tasks `DONE` | open workshop QC | `workshop.stage_changed` |
| `QUALITY_INSPECTION` | `READY_FOR_DELIVERY` | WM | workshop QC passed | enqueue `IssueInvoice`; schedule delivery | `workshop.stage_changed` |
| `READY_FOR_DELIVERY` | `OUT_FOR_DELIVERY` | MECH | delivery assignment `ACCEPTED` + dispatch handover | enable delivery location sharing | `workshop.stage_changed` |
| `OUT_FOR_DELIVERY` | `VEHICLE_DELIVERED` | MECH | customer delivery handover recorded | stop location sharing; transition to `PAYMENT_PENDING` if unpaid else `PAYMENT_COMPLETED` | `workshop.stage_changed` |

### 2.2 Other aggregate state machines

| Aggregate | Transitions | Key guards & events |
|---|---|---|
| `booking_holds.status` | `ACTIVE` → `CONVERTED` \| `EXPIRED` \| `RELEASED` | Expiry job releases `slot_capacity` + `RESERVED` assignment (`booking.hold_expired`). |
| `bookings.status` | `CONFIRMED` → `CANCELLED` \| `CLOSED` | `CANCELLED` allowed before `SERVICE_IN_PROGRESS` (customer) or any non-closed stage (ADMIN with reason). `CLOSED` on `PAYMENT_COMPLETED`. |
| `assignments.status` | `RESERVED` → `PENDING_ACCEPTANCE` \| `RELEASED`; `PENDING_ACCEPTANCE` → `ACCEPTED` \| `REJECTED` \| `EXPIRED` \| `RELEASED`; `ACCEPTED` → `COMPLETED` \| `RELEASED` | `REJECTED`/`EXPIRED`/`RELEASED` triggers auto-re-reserve attempt; if none available ⇒ open `NO_MECHANIC` escalation. |
| `estimate_revisions.status` | `DRAFT` → `SENT`; `SENT` → `DECIDED` \| `SUPERSEDED` \| `EXPIRED` | `SENT`/`DECIDED` immutable (DB trigger). `Revise()` marks prior `SENT` as `SUPERSEDED` and creates new `DRAFT`. |
| `workshop_transfers.status` | `REQUESTED` → `CUSTOMER_APPROVED` \| `CUSTOMER_DECLINED` \| `CANCELLED`; `CUSTOMER_APPROVED` → `PICKUP_SCHEDULED` → `PICKED_UP` → `AT_WORKSHOP` → `RETURNED` | Customer approval mandatory before pickup. |
| `job_cards.status` | `OPEN` → `IN_PROGRESS` ↔ `ON_HOLD` → `QC_PASSED` → `CLOSED` | `ON_HOLD` requires reason (e.g. `PARTS_UNAVAILABLE`) + revised `promised_ready_at`. |
| `payment_orders.status` | `CREATED` → `ATTEMPTED` → `PAID` \| `EXPIRED` \| `CANCELLED` | Single open order per `(booking_id, purpose)`. |
| `payments.status` | `AUTHORIZED` → `CAPTURED` \| `FAILED`; `CAPTURED` → `PARTIALLY_REFUNDED` \| `REFUNDED` | `application=APPLIED` if within balance due; `EXCESS` if duplicate capture ⇒ open `PAYMENT_MISMATCH` escalation + `payment.duplicate_detected`. |
| `invoices.status` | `DRAFT` → `ISSUED` → `PARTIALLY_PAID` → `PAID`; `ISSUED` → `VOID` (only via credit note) | Gapless FY number assigned at `ISSUED`. |
| `warranties.status` | `ACTIVE` → `EXPIRED` \| `VOID` | Activated on `PAYMENT_COMPLETED` for eligible packages. |
| `warranty_claims.status` | `OPEN` → `UNDER_REVIEW` → `APPROVED` \| `REJECTED`; `APPROVED` → `RESOLVED` → `CLOSED`; `REJECTED` → `CLOSED` | Admin/Support reviews; `RESOLVED` may link a follow-up booking. |
| `support_tickets.status` | `OPEN` → `IN_PROGRESS` ↔ `WAITING_CUSTOMER` → `RESOLVED` → `CLOSED` | `DISPUTE` category automatically places an `evidence_hold` on the booking. |
| `escalations.status` | `OPEN` → `ACKNOWLEDGED` → `RESOLVED` | Deduplicated on `dedupe_key` while open/acknowledged; SLA job emits `escalation.sla_breached`. |
| `mechanics.verification_status` | `PENDING_DOCUMENTS` → `UNDER_REVIEW` → `VERIFIED` \| `REJECTED`; `VERIFIED` → `SUSPENDED` → `VERIFIED` | Only `VERIFIED` mechanics are eligible for dispatch; `SUSPENDED` revokes sessions + releases open assignments. |
| `scheduled_reminders.status` | `PENDING` → `FIRED` \| `CANCELLED` \| `SKIPPED` \| `FAILED` | Version check at fire time (`schedule_version`) moves stale rows to `SKIPPED`. |

---

## 3. Core algorithms

1. **Slot availability (`Scheduling.AvailableSlots`, Asia/Kolkata):**
   For each local date in `[fromDate, toDate]`: skip if in `holidays` (global or zone). Read `zone_slot_rules` for weekday → generate slot starts `[open, close - duration)` on `slot_minutes` grid. Filter out slots where `slotStart < now + cutoff_minutes`. For each slot: compute `jobWindow = [slotStart - travelBuffer, slotStart + duration + postBuffer)`. Check `slot_capacity.reserved < capacity` AND count eligible mechanics (`VERIFIED`, `is_active`, covers `zoneID`, has all required `skills`, on shift for `jobWindow`, no `time_off`, no overlapping assignment in `RESERVED|PENDING_ACCEPTANCE|ACCEPTED`). Return `status = AVAILABLE | FULL | CUTOFF` and `remaining = min(capacity - reserved, eligibleCount)`.
2. **Hold creation (`Bookings.Hold`, ADR-005 lock order):**
   Validate customer active holds (`< 1` per vehicle, `< 2` per customer). In one tx: (a) `SELECT … FOR UPDATE` `slot_capacity` row (upsert from rule if missing), assert `reserved < capacity`; (b) rank eligible mechanics (least-loaded today, closest home base, skill match), `SELECT … FOR UPDATE` chosen mechanic row, insert `assignments(status='RESERVED', kind='SERVICE', reserved_from, reserved_to)` — exclusion constraint guarantees no cross-zone overlap; if conflict, try next candidate; if none ⇒ `409 SLOT_UNAVAILABLE`; (c) increment `slot_capacity.reserved`; (d) compute deterministic `Pricing.Quote`; (e) insert `booking_holds(expires_at = now + hold_minutes)` + schedule River `ExpireHold` job; (f) emit `booking.held`.
3. **Booking confirm (`Bookings.Confirm`):**
   Idempotent on `(principal_id, Idempotency-Key)`. In one tx: lock `booking_holds` (`status=ACTIVE`, `expires_at > now`, belongs to customer); verify `quotedTotal` matches snapshot (else `409 VERSION_CONFLICT` with fresh quote); insert `bookings(status='CONFIRMED', stage='BOOKING_CONFIRMED', schedule_version=1)` with immutable `price_snapshot` and `address_snapshot`; re-point `RESERVED` assignment to `booking_id`; mark hold `CONVERTED`; call `Notifications.ScheduleReminders(tx, booking)` for configured offsets (T-24h, T-2h, T-30m IST); emit `booking.confirmed` (triggers auto-offer job + confirmation notifications).
4. **Reschedule (`Bookings.Reschedule`):**
   Customer holds new slot first (`newHoldID`). In one tx: lock booking (`version` match, stage before `MECHANIC_ON_THE_WAY`); release old `slot_capacity` and old assignment (`RELEASED`); attach new hold's assignment + update booking window; increment `schedule_version` and `version`; cancel old `scheduled_reminders` (`CANCELLED`) and schedule new ones in the same tx; emit `booking.rescheduled`.
5. **Cancel (`Bookings.Cancel`):**
   Compute `CancellationQuote` from `app_settings` policy (free until `free_cancel_cutoff_minutes`, else fee). In one tx: set `status=CANCELLED` (stage frozen), increment `version`; release `slot_capacity` if outside non-refundable window; mark active assignment `RELEASED`; cancel all `PENDING` `scheduled_reminders`; emit `booking.cancelled` (notifies customer + mechanic).
6. **Address change (`Bookings.ChangeAddress`):**
   Allowed before `MECHANIC_ON_THE_WAY`. Re-run `Serviceability.Check` (outside ⇒ `422 NOT_SERVICEABLE`). Re-quote travel charge; if zone changed, verify current mechanic covers new zone else re-reserve. Update `address_snapshot`, increment `schedule_version` and `version`, emit `booking.address_changed`.
7. **Dispatch suggestion ranking (`Dispatch.Suggest`):**
   Filter `VERIFIED` + `is_active` mechanics covering `zoneID`, holding all required skills, on shift, no overlapping active assignment. Score by: `0.45 * normalized_distance_from_prev_job_or_base + 0.35 * today_load_ratio + 0.20 * acceptance_rate_30d`.
8. **Acceptance-window expiry & delay watchdogs:**
   `ExpireOffer` fires at `respond_by`: if still `PENDING_ACCEPTANCE`, set `EXPIRED`, attempt auto-re-reserve, else open `ASSIGNMENT_EXPIRED` escalation. `DetectDelays` runs every 5 min: if `MECHANIC_ON_THE_WAY` and `eta > slot_start + delay_threshold_min` (or `MECHANIC_ASSIGNED` past `slot_start`), open `DELAY` escalation and emit `assignment.delayed`.
9. **Pricing & GST (`Pricing.Quote` / `PriceLines`):**
   Resolve `price_rules` by `(service_id|package_id, vehicle_segment, fuel_type?)` active on booking date. Add `zones.travel_charge_paise` if doorstep. Apply discount rules (capped at subtotal). For each line, compute tax using `tax_rates.rate_bps` (intra-Karnataka supply ⇒ split 50/50 into `cgst_paise` and `sgst_paise`; `VERIFY:` exact SAC/HSN codes and GST rates with accountant, B5). Round each line tax with half-up to nearest paise, then sum lines for total.
10. **Payment reconciliation & duplicate detection:**
    Unique constraint `(provider, provider_payment_id)` makes webhook + client-verify idempotent. First capture transitions `payment_orders` → `PAID`, marks `application=APPLIED`, updates invoice & booking stage. Any second distinct capture for an already-paid order is stored with `application=EXCESS`, emits `payment.duplicate_detected`, and opens a `PAYMENT_MISMATCH` escalation for Finance refund. A River reconciliation job polls Razorpay for orders stuck in `ATTEMPTED` > 10 min (scenario 16).
11. **Gapless FY invoice numbering:**
    Indian FY = `Apr 1 – Mar 31` (e.g. `2026-27`, prefix `GG/26-27/000001`). On `IssueInvoice`, `SELECT last_number FROM invoice_counters WHERE series=$1 AND fy=$2 FOR UPDATE`, increment by 1, format, insert `invoices` in the same tx.
12. **Warranty activation & claim eligibility:**
    On `booking.stage_changed` → `PAYMENT_COMPLETED`, for each booking item whose service has a `warranty_policy_id`, insert `warranties(status='ACTIVE', starts_at=paid_at, ends_at=paid_at + duration_days, terms_snapshot=policy)` idempotently on `(booking_id, warranty_policy_id)`. Claim requires `status='ACTIVE'`, `now <= ends_at`, and no other open claim for the same covered item.
13. **Location acceptance (ADR-008):**
    `PostLocations` accepts pings only when assignment is `ACCEPTED` and booking stage is `MECHANIC_ON_THE_WAY`, `MECHANIC_ARRIVED`, `VEHICLE_PICKED_UP`, or `OUT_FOR_DELIVERY` and `location_sharing_enabled=true`. Upserts `mechanic_locations` (latest) and appends to `location_trail` (pruned by daily job after `location_retention_days`, default 7).

---

## 4. Authorization matrix

Enforced inside **application services** (never only in HTTP middleware).

| Resource | CUST | MECH | DISP | WM | SUPP | FIN | ADMIN |
|---|---|---|---|---|---|---|---|
| Own profile / addresses / vehicles / bookings | RW (own) | — | R | R | R | R | RW |
| Public catalogue / serviceability / slots | R | R | R | R | R | R | R |
| Mechanic jobs / inspection / estimates | — | RW (assigned only) | R | R | R | — | R |
| Dispatch assign / reassign / escalate | — | — | RW | R | — | — | RW |
| Mechanic onboarding / verify / suspend | — | R (self) | R | — | — | — | RW |
| Catalogue / pricing / zones / slot rules / settings | — | — | R | R | R | R | RW |
| Workshop intake / job cards / QC / delivery | — | R/handover (assigned) | R | RW | R | — | RW |
| Payments / cash confirm / refunds / invoices | R (own) / pay | record cash (assigned) | R | R | R | RW | RW |
| Warranty claims | create/R (own) | — | R | R | RW | — | RW |
| Support tickets / escalations | create/R (own, PUBLIC) | — | RW (escalations) | R | RW | R | RW |
| Audit log / analytics | — | — | R (ops KPIs) | R (workshop) | R | R (finance) | R (all) |

**Resource-level PII rule (ADR-011):** A mechanic sees customer phone and full street address **only** when `assignments.status = 'ACCEPTED'` and `now <= completed_at + 24h` (or not yet completed). Before acceptance (`PENDING_ACCEPTANCE`), only area/zone name, approximate distance, vehicle model, and service summary are returned.

---

## 5. Event catalogue

Extends ADR-007 with A6/A7 proposals. Consumers: **N** Notifications · **RT** Realtime · **TL** Customer timeline · **AN** Analytics · **AU** Audit.

| Event | Key payload fields | Consumers |
|---|---|---|
| `booking.held`, `booking.hold_expired` | `hold_id, customer_id, zone_id, slot_start` | AN |
| `booking.confirmed` | `booking_id, ref, customer_id, zone_id, slot_start, total_paise` | N, RT, TL, AN |
| `booking.rescheduled` | `booking_id, old_slot_start, new_slot_start, schedule_version` | N, RT, TL, AN |
| `booking.cancelled` | `booking_id, cancelled_by_role, reason, fee_paise` | N, RT, TL, AN |
| `booking.address_changed` | `booking_id, old_zone_id, new_zone_id, schedule_version` | N, RT, TL |
| `booking.stage_changed` | `booking_id, from_stage, to_stage, actor_role` | N, RT, TL, AN |
| `booking.closed`, `booking.follow_up_created` | `booking_id, parent_booking_id?` | TL, AN |
| `booking.assignment_at_risk`, `booking.customer_unreachable`, `booking.evidence_waived` | `booking_id, assignment_id?, reason` | N, RT, AU |
| `assignment.reserved`, `assignment.offered`, `assignment.accepted`, `assignment.rejected`, `assignment.expired`, `assignment.released`, `assignment.delayed` | `assignment_id, booking_id, mechanic_id, kind, expected_end_at?, reason?` | N, RT, AN |
| `tracking.approach_detected` | `booking_id, assignment_id, eta_minutes` | N, RT |
| `tracking.location_updated` | `booking_id, lat, lng, recorded_at` (ephemeral, not in `domain_events`) | RT |
| `inspection.submitted` | `inspection_id, booking_id, additional_work` | N, RT, TL |
| `estimate.sent`, `estimate.revised`, `estimate.decided`, `estimate.expired` | `estimate_id, revision_id, booking_id, outcome?, total_paise` | N, RT, TL, AN |
| `estimate.override_requested`, `estimate.override_decided` | `override_id, booking_id, approved, reason` | RT, AU |
| `workshop.transfer_requested`, `workshop.transfer_decided`, `workshop.stage_changed`, `workshop.job_card_changed`, `workshop.delayed` | `transfer_id?, job_card_id?, booking_id, stage?, promised_ready_at?` | N, RT, TL, AN |
| `payment.order_created`, `payment.captured`, `payment.failed`, `payment.duplicate_detected`, `payment.refunded` | `payment_id?, order_id, booking_id, amount_paise, is_duplicate?` | N, RT, TL, AN |
| `invoice.issued`, `invoice.voided` | `invoice_id, booking_id, number, total_paise` | N, RT, TL |
| `warranty.activated`, `warranty.voided`, `warranty.claim_opened`, `warranty.claim_status_changed`, `warranty.claim_resolved` | `warranty_id, claim_id?, booking_id, status` | N, RT, TL, AN |
| `support.ticket_opened`, `support.ticket_updated` | `ticket_id, booking_id?, category, status` | N, RT |
| `escalation.opened`, `escalation.acknowledged`, `escalation.sla_breached`, `escalation.resolved` | `escalation_id, type, subject_id, severity` | N, RT |
| `mechanic.verification_changed`, `mechanic.availability_changed` | `mechanic_id, from, to` | RT, AU |
| `notification.escalated`, `notification.provider_circuit_opened`, `notification.provider_circuit_closed`, `communication.consent_changed` | `notification_id?, provider?, channel?, user_id?` | RT, AU |
| `serviceability.lead_captured` | `lead_id, pincode` | AN |

---

## 6. Error code catalogue (RFC 9457 `code`)

| Code | HTTP | Meaning |
|---|---|---|
| `VALIDATION_FAILED` | 400 | Schema or field validation error (`errors[]` populated) |
| `UNAUTHENTICATED` | 401 | Missing, expired, or revoked session |
| `OTP_INVALID` / `OTP_EXPIRED` / `OTP_LOCKED` | 401 / 429 | OTP wrong, expired, or max attempts exceeded |
| `FORBIDDEN` | 403 | Role or resource-level permission denied |
| `NOT_FOUND` | 404 | Resource does not exist or is not visible to principal |
| `SLOT_UNAVAILABLE` | 409 | Zone capacity full or no eligible mechanic free |
| `MECHANIC_TIME_CONFLICT` | 409 | Mechanic already reserved/assigned for overlapping window |
| `MECHANIC_NOT_ELIGIBLE` | 409 | Mechanic unverified, suspended, lacks skill, or outside zone |
| `INVALID_STATE_TRANSITION` | 409 | Aggregate cannot transition from current state |
| `VERSION_CONFLICT` | 409 | Optimistic-lock `version` / `If-Match` mismatch |
| `HOLD_EXPIRED` | 410 | Booking hold has expired |
| `HOLD_LIMIT_REACHED` | 422 | Customer/vehicle active hold cap reached |
| `NOT_SERVICEABLE` | 422 | Location outside active South Bangalore zones or service restricted |
| `ESTIMATE_NOT_APPROVED` | 422 | Attempted work on unapproved estimate lines |
| `EVIDENCE_REQUIRED` | 422 | Required inspection/completion photos missing and no waiver |
| `CANCELLATION_NOT_ALLOWED` | 422 | Past cancellation cutoff or stage not cancellable |
| `IDEMPOTENCY_KEY_REUSED` | 422 | Same `Idempotency-Key` sent with different request payload |
| `MEDIA_INVALID` | 422 | File type/size/upload verification failed |
| `PAYMENT_SIGNATURE_INVALID` | 400 | Razorpay checkout or webhook signature mismatch |
| `RATE_LIMITED` | 429 | Rate limit exceeded (`Retry-After` header set) |
| `PROVIDER_NOT_CONFIGURED` | 501 | Optional provider (e.g. vehicle registration lookup) not configured |
| `INTERNAL` | 500 | Unexpected server error |

---

## 7. Decisions & open questions

- **Accepted A6/A7 proposals:** `bookings.schedule_version`, `escalations` cross-cutting module, `assignments.status=RESERVED` at hold/confirm (ADR-005 rev.2), `payments.application=APPLIED|EXCESS`, `serviceability.lead_captured`, `notification.*` ops events.
- **ADR change requests:** none (ADR-005, ADR-006, ADR-009, ADR-011, ADR-017, ADR-018 already updated).
- **Open business questions:** covered by PRD §5 (B1–B12) and `docs/qa/SCENARIOS.md` §29 (timers/SLAs, cancellation fees, safety-decline acknowledgement, GST SAC/HSN rates).

