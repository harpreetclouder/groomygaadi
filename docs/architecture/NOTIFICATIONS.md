# GroomyGaadi — Notification & Communication Engine (Design)

| | |
|---|---|
| Owner | A6 (Notifications) · task S0-06 |
| Status | **DRAFT** — Sprint 0 design for blueprint review (S0-08). No code. |
| Binding inputs | MASTER_BRIEF §6, §12 (esp. 18–20), §13 · ADR-004/006/007/008/009/011/012/014 · PRD US-NT-1, US-BK-2, US-DP-1/2 |
| Reconcile with | `docs/architecture/DOMAIN_MODEL.md` (A3, written in parallel — not edited here) |

Markers used in this document:
- **PROPOSED** — new event, column or state that A3/A0 must accept before it is binding.
- **VERIFY:** — regulatory or provider detail to confirm against the named source before implementation.
- **DRAFT** — copy or business data that needs business approval and provider registration.

---

## 0. Principles and scope

1. **Server-side only.** Frontends never send or trigger messages. They call domain APIs; messages derive from
   domain events committed by the Go backend. Frontends only read the in-app inbox / history and manage consent
   through `/v1/me/*` and `/v1/mechanic/*`.
2. **Transactional outbox (ADR-006).** The domain change, its `domain_events` row and the River job that will
   notify are written in one transaction. Commit ⇒ the notification will eventually be processed; rollback ⇒
   nothing is sent.
3. **Two levels.** A `notification` is one logical message to one recipient for one intent. A
   `notification_delivery` is one channel/provider attempt chain for that notification.
4. **Independence.** Delivery outcome never changes business state; business state never waits for delivery.
5. **Official channels only.** Meta WhatsApp Cloud API (or an authorized BSP behind the same interface),
   DLT-registered SMS via MSG91, Exotel voice. No unofficial WhatsApp automation (WhatsApp Web clients,
   personal numbers, browser scripting) under any circumstance.
6. **No fake success (ADR-012).** Sandbox adapters record to `sandbox_outbox` with `is_sandbox=true`; the ops
   console labels them "SANDBOX — not delivered"; production refuses to start with a sandbox adapter.
7. **Privacy by default (ADR-011).** External messages (WhatsApp/SMS/voice) to mechanics never carry customer
   name, address, phone or registration number. Those appear only in-app, inside the ADR-011 access window.
8. **Calm communication.** One external message per meaningful change; ephemeral updates are dropped when
   superseded; quiet hours for non-urgent messages; strict voice limits.

**MVP scope:** transactional/service messages only. No marketing sends in MVP (promotional consent is captured
separately for the future).

**Channels**

| Code | Channel | Audience | Notes |
|---|---|---|---|
| `APP` | In-app inbox + realtime (ADR-008) | customer web, mechanic PWA, ops console | Persisted row + `pg_notify` fan-out; READ on client ack. Web Push for the mechanic PWA is a future option (A0 decision). |
| `WA` | WhatsApp template messages | customers (opt-in), mechanics, on-call ops | Meta Cloud API, approved templates only. |
| `SMS` | DLT-registered SMS | all | MSG91 primary; optional secondary provider slot. |
| `VOICE` | Automated call (static TTS flow) | mechanics and on-call ops only | Exotel. No automated customer calls in MVP. |
| `EMAIL` | Email | customers with verified email + consent | Optional; receipts and documents. |

**Module layout (A6-owned, per PROJECT_PLAN)**

```
services/api/internal/notifications/
  rules/       event → notification plan registry (Go code, table-tested; channel bindings toggled from DB)
  reminders/   ReminderScheduler — called by domain services inside their transactions
  dispatch/    River workers: notify.dispatch, notify.reminder, notify.deliver, notify.fallback_check,
               notify.webhook; periodic: notify.reconcile, notify.provider_health, notify.sweep, notify.retention
  templates/   rendering + variable validation (length, charset, count)
  consent/     consent evaluation, STOP/START keyword handling
  ops/         ops API handlers (history, retry, resend, resolve, replay)
services/api/internal/providers/{sms,whatsapp,voice,email}/   real adapters + sandbox adapters
```
OTP delivery is invoked by Identity (A3) through the A6-owned `OTPSender` adapter.

---

## 1. Pipeline

### 1.1 Sequence diagram

```
 Domain service     Postgres               notify.dispatch     notify.deliver     Adapter -> Provider       /v1/webhooks/*
 (Bookings, ...)    (domain + River)        worker              worker             (Meta/MSG91/Exotel)       handler
      |                  |                      |                   |                      |                      |
  1   |== BEGIN ========>|                      |                   |                      |                      |
      |  UPDATE booking (guarded; version++, schedule_version++ if slot/location changed)  |                      |
      |  INSERT domain_events (e.g. booking.confirmed)              |                      |                      |
      |  ReminderScheduler.Replace(): scheduled_reminders + River jobs (ScheduledAt)       |                      |
      |  InsertTx notify.dispatch{event_id}  (unique by args)       |                      |                      |
      |== COMMIT =======>|  all or nothing      |                   |                      |                      |
  2   |                  |--- job available --->|                   |                      |                      |
      |                  |                      | load event + read model                  |                      |
      |                  |                      | RULES: recipients -> consent -> channel health -> quiet hours    |
      |                  |                      |        -> channel chain -> masked variables -> dedupe key        |
  3   |                  |<== BEGIN; INSERT notifications ON CONFLICT (dedupe_key) DO NOTHING                     |
      |                  |    INSERT notification_deliveries (APP + first external step)                          |
      |                  |    InsertTx notify.deliver{delivery_id} ScheduledAt = not_before                       |
      |                  |    INSERT notification_event_receipts(event_id); COMMIT                                |
  4   |                  |--- job available ----------------------->|                      |                      |
      |                  |<== guard: still relevant? consent? not expired? -> status SENDING (commit)             |
      |                  |                      |                   |-- Send(tpl, vars) -->|                      |
      |                  |                      |                   |<-- provider msg id --|                      |
      |                  |<== ACCEPTED + provider_message_id; InsertTx notify.fallback_check{at accepted+window}  |
  5   |                  |                      |                   |                      |-- status callback -->|
      |                  |<== verify signature on raw body; INSERT provider_webhook_events (unique);             |
      |                  |    InsertTx notify.webhook{id}; respond 200                                            |
  6   |                  |== notify.webhook: parse -> match delivery -> monotonic status (SENT/DELIVERED/READ/FAILED)
  7   |                  |== FAILED, or fallback_check sees no DELIVERED: INSERT next-step delivery + notify.deliver
      |                  |== chain exhausted: notification FAILED -> notification.escalated -> ops alert (P1/P2/P3)
```

### 1.2 Steps in detail

**Step 1 — Emit (inside the domain transaction; A3-owned code paths).**
A3's platform helper `events.Publish(ctx, tx, evt)` (**PROPOSED** contract) inserts the `domain_events` row and,
for each subscriber registered for that event type, a River job via `InsertTx`. Notifications subscribes with
`notify.dispatch{event_id}` (unique by args). Reminder rows/jobs are created or cancelled in the same transaction
through `ReminderScheduler` (§3.4).

**Step 2 — Dispatch (`notify.dispatch`, queue `notify_dispatch`).** Loads the event plus a read model (booking,
assignment, users, consents). The rule registry returns zero or more plans
`{template_key, audience, recipient, priority, chain, dedupe_scope, expires_at, critical}`. For each plan:

| Order | Rule step | Behaviour |
|---|---|---|
| a | Recipient resolution | Customer = `booking.customer_id`. Mechanic = the assignment named in the event payload (never "whoever is current" for assignment events). Ops = on-call roster setting. |
| b | Consent | Per channel + purpose (§5). No WhatsApp opt-in ⇒ `WA` removed from the chain. Withdrawn channel never used. |
| c | Channel health | Provider circuit `OPEN` ⇒ step skipped (§4.5). WhatsApp `RECIPIENT_UNREACHABLE` for this number in the last 7 days ⇒ chain starts at `SMS`. |
| d | Priority + quiet hours | Sets `not_before` (§5.5). In-app is never deferred. |
| e | Volume guard | More than 6 external STANDARD/LOW messages to one recipient for one booking in a rolling hour ⇒ extra ones go `APP` only (configurable). |
| f | Masking | Variables come from audience-specific builders. The mechanic builder has no access to customer address/phone/name fields at all (type-level separation), so external mechanic messages cannot carry them. |
| g | Persist | One transaction: insert `notifications` (`ON CONFLICT (dedupe_key) DO NOTHING`); if inserted, insert first-wave deliveries (`APP` + first external step) and `InsertTx notify.deliver{delivery_id}` with `ScheduledAt = not_before`; insert `notification_event_receipts`. |

Errors ⇒ River retry with the custom backoff (§4.1). After max attempts the job is discarded and visible as DEAD.

**Step 3 — Deliver (`notify.deliver{delivery_id}`).** Separate queues per channel (`notify_wa`, `notify_sms`,
`notify_voice`, `notify_email`) so one slow provider cannot starve the others; `notify_voice` concurrency is kept
below Exotel's documented 20 calls/min.
1. Fresh read under `FOR UPDATE`: delivery must be `PENDING`; notification not `CANCELLED`; `now < expires_at`;
   consent still granted; template-specific relevance guard (e.g. `cust.mechanic_on_the_way` is cancelled with
   reason `SUPERSEDED` if the booking is already `MECHANIC_ARRIVED`; reminders re-check `schedule_version`).
   Quiet hours ⇒ `river.JobSnooze` until the window opens (does not consume an attempt).
2. Mark `SENDING` and commit **before** calling the provider (crash-safe; see §4.4).
3. Render the exact template version; validate variable count, max length and charset (GSM-7 for SMS).
4. Call the adapter with a context deadline. Success ⇒ `ACCEPTED` + `provider_message_id`; if the chain has a
   next step, `InsertTx notify.fallback_check` at `accepted_at + fallback window`. Errors ⇒ classified (§4.2).
5. `APP` deliveries are written as `DELIVERED` inside the dispatch transaction and fanned out via `pg_notify`;
   they become `READ` when the client acknowledges.

**Step 4 — Webhooks.** `GET|POST /v1/webhooks/whatsapp/meta`, `POST /v1/webhooks/sms/msg91/{secret}`,
`POST /v1/webhooks/voice/exotel?d={delivery_id}&sig={hmac}`. The handler verifies authenticity on the raw body,
inserts `provider_webhook_events` (unique per provider + dedupe key; duplicates answer 200 and do nothing),
enqueues `notify.webhook{id}` in the same transaction and returns 200 quickly. No parsing work inline. Invalid
signatures ⇒ 401, only metadata stored (no body), rate-limited, counted for security monitoring.

**Step 5 — Status processing (`notify.webhook`).** The provider's `DeliveryStatusParser` yields status updates,
inbound messages, template events and preference events. Matching order: `(provider, provider_message_id)` ⇒
correlation id (WhatsApp `biz_opaque_callback_data`, Exotel signed callback query) ⇒ otherwise parked as
`UNMATCHED` and re-tried for 10 minutes (covers a webhook arriving before our `ACCEPTED` commit), then logged.
Status application is **monotonic**: `PENDING < SENDING < ACCEPTED < SENT < DELIVERED < READ`; `FAILED` is accepted
only from `≤ SENT`; terminal states never regress; timestamps are set-if-null. `READ` implies delivered (Meta may
skip the `delivered` webhook). Any external delivery reaching `DELIVERED`/`READ` ⇒ notification `DELIVERED` and
pending `fallback_check` jobs are cancelled.

**Step 6 — Fallback and escalation.** Triggers: permanent error, `FAILED` webhook, `fallback_check` finding no
`DELIVERED` within the window, retries exhausted. Action: insert the next chain step (`fallback_of_id` set) and
enqueue `notify.deliver`. Chain exhausted ⇒ notification `FAILED`; for critical templates emit
`notification.escalated` (**PROPOSED**) ⇒ ops alert (§4.6).

### 1.3 Rule registry shape (design)

```go
// Rules live in code (reviewed, table-tested). Ops can disable a template/channel binding from the DB
// (notification_templates.is_active) without a deploy, but cannot invent new routing.
type Rule struct {
	EventType   string                         // ADR-007 name, e.g. "booking.stage_changed"
	When        func(e Event) bool             // e.g. payload "to" == "MECHANIC_ON_THE_WAY"
	Template    string                         // e.g. "cust.mechanic_on_the_way"
	Audience    Audience                       // CUSTOMER, MECHANIC, OPS
	Priority    Priority                       // URGENT, STANDARD, LOW
	Critical    bool                           // escalate to ops if every channel fails
	Chain       []Step                         // e.g. {APP, parallel}, {WA}, {SMS}
	Success     SuccessCondition               // DELIVERED (default) or READ (mechanic APP-first chains)
	DedupeScope func(e Event) string
	ExpiresAt   func(e Event, rm ReadModel) *time.Time
	Superseded  func(rm ReadModel) bool        // evaluated again at deliver time
}
```

Notification-level status follows the **external** chain when one exists (so "in-app delivered, WhatsApp and SMS
failed" is `FAILED`, not hidden), otherwise the `APP` delivery.

### 1.4 Recoverability

- **Booking confirmation is independent of delivery.** The booking transaction performs no network I/O; it only
  writes rows and jobs. A provider outage cannot fail or slow a confirmation. The customer's confirmation screen is
  driven by the committed booking (US-BK-1), not by a message send.
- **Notification delivery is independently recoverable.** `domain_events` is the source of truth; every pipeline
  step is persisted; jobs retry; every step is idempotent (dedupe key, delivery id, monotonic status).
- **Sweeper `notify.sweep` (every 5 min):** subscribed `domain_events` older than 2 minutes without a
  `notification_event_receipts` row ⇒ enqueue `notify.dispatch` (unique). Covers discarded jobs, a code path that
  forgot to enqueue, and restored backups.
- **Reconciler `notify.reconcile` (every 2 min):** deliveries stuck in `SENDING` > 2 min (worker crash or ambiguous
  timeout) are resolved by correlation (did a webhook arrive?) or a provider status lookup (Exotel call details;
  MSG91 report API — VERIFY availability); deliveries `ACCEPTED`/`SENT` past the channel TTL without a terminal
  status ⇒ `EXPIRED` ⇒ fallback if still relevant.
- **After a point-in-time restore:** the sweeper re-derives missing notifications; dedupe keys stop re-sends of
  anything recorded. Messages sent after the restore point but lost with it may be sent again — documented,
  accepted risk.

**Replay tooling (ops API + optional engineer CLI in the same binary, e.g. `gg notify replay-event`).** Every action
requires `Idempotency-Key` (ADR-009) and writes `audit_log` (ADR-007).

| Action | Scope | Roles | Effect | Safeguard |
|---|---|---|---|---|
| Replay event | one `domain_events` row | DISPATCHER, ADMIN | Re-enqueue `notify.dispatch` (new nonce arg) | Dedupe keys ⇒ only missing notifications are created |
| Retry delivery | one `FAILED`/`DEAD`/`EXPIRED` delivery | DISPATCHER, SUPPORT_AGENT | New delivery row, `manual_retry_no + 1`, same channel | Guards re-run; expired notifications need an override reason |
| Resend via channel | one notification | DISPATCHER, SUPPORT_AGENT | New notification, `resent_from_id`, key suffix `\|resend:{n}` | Max 3 per notification |
| Bulk retry | filter: provider, time window, status, template | ADMIN | Dry-run count ⇒ confirm ⇒ enqueue | Expired/superseded items excluded by guards |
| Mark resolved | one notification | DISPATCHER, SUPPORT_AGENT | `resolved_at/by/note` (e.g. "called customer") | Note required |
| Cancel pending | one notification | DISPATCHER | Cancel deliveries + River jobs (`JobCancelTx`) | Audited |

---

## 2. Event → notification matrix

### 2.1 Legend

- **Channels:** `A + B` = parallel deliveries; `A → B` = B only if A fails or is not delivered within the
  fallback window; `EMAIL?` = only if a verified email exists and email consent is granted. `WA` is used only with
  WhatsApp opt-in; otherwise the chain starts at `SMS`.
- **Priority:** `U` urgent (ignores quiet hours; fallback window 3 min) · `S` standard (08:00–21:00; window 10 min)
  · `L` low (10:00–20:00; window 30 min). All times Asia/Kolkata.
- **WA cat.:** WhatsApp template category. **DLT SMS:** `Yes` = SMS step active (Service-Implicit DLT template);
  `Reg.` = register the DLT template but SMS fallback is off by default (lets ops enable it without registration
  lead time).
- **Dedupe key** = `{template_key}|{audience}:{recipient_id}|{scope}`; only the scope is shown below.
- Triggers use ADR-007 names; `stage→X` means `booking.stage_changed` with payload `to = X`; `wstage→X` means
  `workshop.stage_changed` with `to = X`; `reminder KIND` means a `scheduled_reminders` row firing (§3).

### 2.2 Customer messages (the 18 in MASTER_BRIEF §6)

Interpretation (please confirm): §6 lists "booking confirmed" and "confirmation message" separately. C01 is the
immediate in-app (and optional email) receipt; C02 is the WhatsApp/SMS confirmation message.

| ID | Message | Trigger | Channels | Template key | Variables | WA cat. | DLT SMS | Timing · prio | Dedupe scope |
|---|---|---|---|---|---|---|---|---|---|
| C01 | Booking confirmed (receipt) | `booking.confirmed` | APP + EMAIL? | `cust.booking_receipt` | booking_ref, service_name, vehicle_label, slot_date, slot_time, address_label, price_total, booking_url | — | — | Immediate · U | `booking:{id}` |
| C02 | Confirmation message | `booking.confirmed` | WA → SMS | `cust.booking_confirmation` | booking_ref, service_name, vehicle_label, slot_date, slot_time, est_total, booking_url | UTILITY | Yes | Immediate · U · critical | `booking:{id}` |
| C03 | Reminder 1 day before | reminder `CUSTOMER_T24H` | APP + WA → SMS | `cust.reminder_day_before` | service_name, vehicle_label, slot_date, slot_time, booking_ref, booking_url | UTILITY (TTL 2 h) | Yes | slot − 24 h (§3) · S | `booking:{id}:T24H:sv{schedule_version}` |
| C04 | Reminder 2 hours before | reminder `CUSTOMER_T2H` | APP + WA → SMS | `cust.reminder_2h` | service_name, slot_time, booking_ref, tracking_url | UTILITY (TTL 30 min) | Yes | slot − 2 h · U | `booking:{id}:T2H:sv{n}` |
| C05 | Reminder 30 min before | reminder `CUSTOMER_T30M` | APP + WA → SMS | `cust.reminder_30m` | booking_ref, slot_time, tracking_url | UTILITY (TTL 15 min) | Yes | slot − 30 min; skipped if stage ≥ `MECHANIC_ON_THE_WAY` · U | `booking:{id}:T30M:sv{n}` |
| C06 | Mechanic assigned | `assignment.accepted` (not `offered`) | APP + WA → SMS | `cust.mechanic_assigned` (or `cust.mechanic_changed`, S04) | mechanic_first_name, booking_ref, slot_date, slot_time, booking_url | UTILITY | Yes | Immediate · S (U if slot < 3 h) | `assignment:{assignment_id}` |
| C07 | Journey started | stage→`MECHANIC_ON_THE_WAY` | APP + WA → SMS | `cust.mechanic_on_the_way` | mechanic_first_name, eta_text, booking_ref, tracking_url | UTILITY (TTL 20 min) | Yes | Immediate · U · superseded at `MECHANIC_ARRIVED` | `assignment:{id}:on_the_way` |
| C08 | Approaching | `tracking.approach_detected` **PROPOSED** | APP + WA → SMS | `cust.mechanic_approaching` | mechanic_first_name, eta_minutes, booking_ref, tracking_url | UTILITY (TTL 10 min) | Yes | Once per assignment when ETA ≤ 10 min or distance ≤ 2 km (config) · U · superseded at arrival | `assignment:{id}:approaching` |
| C09 | Arrived | stage→`MECHANIC_ARRIVED` | APP + WA → SMS | `cust.mechanic_arrived` | mechanic_first_name, booking_ref, booking_url | UTILITY | Yes | Immediate · U | `assignment:{id}:arrived` |
| C10 | Inspection completed | `inspection.submitted` | APP + WA → SMS | `cust.inspection_completed` | booking_ref, report_url | UTILITY | Yes | Immediate · S | `inspection:{inspection_id}` |
| C11 | Estimate ready | `estimate.sent` (revision 1) | APP + WA → SMS + EMAIL? | `cust.estimate_ready` | booking_ref, estimate_total, approve_url | UTILITY | Yes | Immediate · U (work waits on customer) | `estimate:{id}:r{revision}` |
| C12 | Work approved (receipt of decision) | `estimate.decided` with decision APPROVED or PARTIALLY_APPROVED | APP + WA | `cust.work_approved` | approved_count, total_count, approved_total, booking_ref, estimate_url | UTILITY | Reg. | Immediate · S | `estimate:{id}:r{rev}:decision` |
| C13 | Work started | stage→`SERVICE_IN_PROGRESS`; wstage→`REPAIR_IN_PROGRESS` | APP + WA | `cust.work_started` | vehicle_label, expected_completion_time, booking_ref, tracking_url | UTILITY | Reg. | Immediate · S | `booking:{id}:work_started` |
| C14 | Work completed | stage→`SERVICE_COMPLETED` (workshop: covered by S21/S22) | APP + WA → SMS | `cust.work_completed` | vehicle_label, booking_ref, summary_url | UTILITY | Yes | Immediate · S | `booking:{id}:completed` |
| C15 | Payment confirmation | `payment.captured` (not when payload `is_duplicate` — see S13/O10) | APP + WA → SMS + EMAIL? | `cust.payment_received` | amount_rupees, booking_ref, payment_ref, receipt_url | UTILITY | Yes | Immediate · U | `payment:{payment_id}` |
| C16 | Invoice issued | `invoice.issued` | APP + WA → SMS + EMAIL? (WA document header optional) | `cust.invoice_issued` | invoice_number, booking_ref, amount_rupees, invoice_url | UTILITY | Yes | Immediate · S | `invoice:{invoice_id}` |
| C17 | Warranty information | `warranty.activated` | APP + WA → SMS + EMAIL? | `cust.warranty_activated` | booking_ref, warranty_end_date, warranty_url | UTILITY | Yes | Immediate · L | `warranty:{warranty_id}` |
| C18 | Feedback request | reminder `CUSTOMER_FEEDBACK` (+2 h after `PAYMENT_COMPLETED` or `VEHICLE_DELIVERED`) | APP + WA | `cust.feedback_request` | booking_ref, feedback_url | UTILITY — VERIFY (Meta may re-categorise surveys as MARKETING) | Reg. | L; max 1 per booking; not sent while a complaint/dispute ticket is open | `booking:{id}:feedback` |

### 2.3 Mechanic messages (the 11 in MASTER_BRIEF §6)

ADR-011 masking applied strictly: customer address and phone are available **only in-app**, from `ACCEPTED` until
24 h after completion. They are never placed in WhatsApp/SMS bodies or voice calls, because an external message
cannot be revoked when the access window closes. (Business decision N6 in §10.)

| ID | Message | Trigger | Channels | Template key | Variables | WA cat. | DLT SMS | Timing · prio | Dedupe scope | Customer PII allowed? |
|---|---|---|---|---|---|---|---|---|---|---|
| M01 | New job assigned (offer) | `assignment.offered` | APP + WA → SMS; VOICE immediately only if slot starts < 3 h and voice enabled for the mechanic | `mech.job_offered` (+ voice flow `voice.mech_new_job`) | booking_ref, service_name, slot_date, slot_time, locality, accept_by_time, job_url | UTILITY | Yes | Immediate · U · critical if slot < 3 h | `assignment:{id}:offered` | **No.** Locality (area name) only. No name, address, phone, registration number. |
| M02 | Booking details | `assignment.offered` (masked) / `assignment.accepted` (full) | APP job card (carried externally by M01) | — | service, vehicle make/model/fuel/transmission, problem description, photos | — | — | With M01 / M03 | — | Pre-acceptance: vehicle make/model and problem text after automated phone/email redaction. Full after acceptance, in-app only. |
| M03 | Customer address | `assignment.accepted` | APP (job card unlocks address + map pin) + WA → SMS notice | `mech.job_confirmed` | booking_ref, slot_date, slot_time, job_url | UTILITY | Yes | Immediate · U | `assignment:{id}:accepted` | **In-app only**, ACCEPTED → completion + 24 h. External notice says "address is in the app". |
| M04 | Service details | `assignment.offered` | In M01 + APP job card | `mech.job_offered` | service_name, est_duration | — | — | With M01 | — | No PII involved |
| M05 | Appointment date/time | `assignment.offered`, `assignment.accepted` | In M01 / M03 | `mech.job_offered`, `mech.job_confirmed` | slot_date, slot_time | — | — | With M01 / M03 | — | No PII involved |
| M06 | Customer contact (authorized only) | `assignment.accepted` | APP only: "Call customer" via masked call (Exotel bridge) when configured, else number shown in app | — | — | — | — | While ACCEPTED … +24 h | — | **In-app only**, within the ADR-011 window; never external; calls logged |
| M07 | Assignment (acceptance) reminder | reminder `MECHANIC_ACCEPT` (offered_at + 50 % of acceptance window) | APP + WA → SMS; VOICE if enabled and within voice hours | `mech.accept_reminder` (+ `voice.mech_new_job`) | booking_ref, slot_date, slot_time, locality, accept_by_time, job_url | UTILITY | Yes | U; cancelled on accept/reject/expire/release | `assignment:{id}:accept_reminder` | No |
| M08 | Upcoming appointment reminder | reminder `MECHANIC_UPCOMING` (slot − 60 min; ACCEPTED and stage `MECHANIC_ASSIGNED`) | APP + WA → SMS; VOICE off by default (`voice.mech_upcoming_job`) | `mech.upcoming_job` | booking_ref, slot_time, locality, job_url | UTILITY | Yes | U | `assignment:{id}:upcoming:sv{n}` | No (address in app) |
| M09 | Rescheduled / cancelled / removed / location changed | `booking.rescheduled`, `booking.cancelled`, `assignment.released`, `booking.address_changed` — sent to the mechanic of the live assignment (PENDING_ACCEPTANCE or ACCEPTED) | APP + WA → SMS; VOICE if the job starts within 4 h (config) and within voice hours | `mech.job_rescheduled` / `mech.job_cancelled` / `mech.job_unassigned` / `mech.job_location_changed` (+ `voice.mech_urgent_change`) | booking_ref, old_slot, new_slot or slot_date, slot_time, locality, job_url | UTILITY | Yes | Immediate · U · critical | `booking:{id}:rescheduled:sv{n}:a{assignment_id}` / `booking:{id}:cancelled:a{id}` / `assignment:{id}:released` / `booking:{id}:address:sv{n}:a{id}` | No; new address in app only |
| M10 | Customer-approved additional work | `estimate.decided` | APP (realtime) → WA → SMS if not READ in app within 2 min | `mech.work_approved` (decision REJECTED ⇒ `mech.estimate_declined`) | approved_count, total_count, booking_ref, job_url | UTILITY | Yes | U; success = READ | `estimate:{id}:r{rev}:decision` | No |
| M11 | Job completion reminder | reminder `MECHANIC_COMPLETION` (expected_end + 15 min, job not submitted) | APP + WA | `mech.completion_reminder` | booking_ref, job_url | UTILITY | Reg. | S; second check at +60 min ⇒ O06 | `assignment:{id}:completion` | No |

### 2.4 Scenario-driven messages (MASTER_BRIEF §12 and requested cases)

| ID | Scenario | Trigger | Recipient: channels | Template key | Variables | WA cat. | DLT SMS | Timing · prio | Dedupe scope |
|---|---|---|---|---|---|---|---|---|---|
| S01 | No mechanic available (§12-1) | `booking.assignment_at_risk` **PROPOSED** — level OPS at slot − 3 h, level CUSTOMER at slot − 2 h (config), or immediately when zero eligible mechanics exist | Ops: O01. Customer (level CUSTOMER): APP + WA → SMS | `cust.assignment_pending` | booking_ref, slot_date, update_by_time, booking_url | UTILITY | Yes | U · critical | `booking:{id}:at_risk:{level}` |
| S02 | Mechanic rejects (§12-3) | `assignment.rejected` | Ops: O02. Customer: nothing (no visible change yet) | — | — | — | — | Immediate | `assignment:{id}:rejected` |
| S03 | Assignment expired (§12-4) | `assignment.expired` | Mechanic: APP `mech.offer_expired`. Ops: O02 | `mech.offer_expired` (APP only) | booking_ref | — | — | Immediate | `assignment:{id}:expired` |
| S04 | Mechanic replaced after accepting (§12-5) | `assignment.released` (from ACCEPTED), then the next `assignment.accepted` | Customer: APP + WA → SMS on the new acceptance, if the previous mechanic had been communicated; no replacement ⇒ S01 | `cust.mechanic_changed` | mechanic_first_name, booking_ref, slot_time, booking_url | UTILITY | Yes | Immediate · U | `assignment:{new_id}` |
| S05 | Mechanic delayed (§12-6) | `assignment.delayed` **PROPOSED** (source MECHANIC or SYSTEM, new_eta_at) | Customer: APP + WA → SMS (max 2 per assignment; second only if ETA slips ≥ 15 min more). Ops: O03 if > 30 min late | `cust.mechanic_delayed` | booking_ref, new_eta_time, tracking_url | UTILITY | Yes | Immediate · U | `assignment:{id}:delay:{1 or 2}` |
| S06 | Reschedule | `booking.rescheduled` | Customer: APP + WA → SMS + EMAIL?. Mechanic: M09. Reminders replaced in the same tx (§3.4) | `cust.booking_rescheduled` | booking_ref, slot_date, slot_time, booking_url | UTILITY | Yes | Immediate · U | `booking:{id}:rescheduled:sv{n}` |
| S07 | Cancellation (§12-9) | `booking.cancelled` | Customer: APP + WA → SMS + EMAIL?. Mechanic: M09 (critical). All pending reminders cancelled in the same tx | `cust.booking_cancelled` (by customer) / `cust.booking_cancelled_by_us` (by ops/system) | booking_ref, slot_date, booking_url | UTILITY | Yes | Immediate · U · critical (by_us) | `booking:{id}:cancelled` |
| S08 | Address changed (§12-8) | `booking.address_changed` | Customer: APP + WA. Mechanic: `mech.job_location_changed` if the assignment is kept, otherwise `mech.job_unassigned` + new offer | `cust.address_updated` | booking_ref, locality, booking_url | UTILITY | Reg. | Immediate · S | `booking:{id}:address:sv{n}` |
| S09 | Estimate revised | `estimate.revised` (an `estimate.sent` for revision > 1 maps to the same key, so only one message) | Customer: APP + WA → SMS + EMAIL? | `cust.estimate_revised` | booking_ref, estimate_total, approve_url | UTILITY | Yes | Immediate · U | `estimate:{id}:r{rev}` |
| S10 | Estimate rejected (§12-11) | `estimate.decided` with decision REJECTED | Customer: APP + WA. Mechanic: M10 variant | `cust.estimate_declined`, `mech.estimate_declined` | booking_ref, next_steps_url | UTILITY | Reg. | Immediate · S | `estimate:{id}:r{rev}:decision` |
| S11 | Payment due | stage→`PAYMENT_PENDING` | Customer: APP + WA → SMS | `cust.payment_due` | amount_rupees, booking_ref, pay_url | UTILITY | Yes | Immediate · U | `booking:{id}:payment_due:{order_or_invoice_id}` |
| S12 | Payment failed | `payment.failed` | Customer: APP always; WA → SMS only for asynchronous / payment-link attempts (in-session checkout failures are shown inline) | `cust.payment_failed` | amount_rupees, booking_ref, pay_url | UTILITY | Yes | Immediate · S; max 1 per booking per 30 min | `payment_attempt:{id}` |
| S13 | Refund, incl. duplicate payment (§12-17) | `payment.refunded` (refund created; VERIFY with A3 whether the event fires on creation or processing) | Customer: APP + WA → SMS + EMAIL? | `cust.refund_initiated` | amount_rupees, booking_ref, refund_ref, refund_timeline_text (config) | UTILITY | Yes | Immediate · S | `refund:{refund_id}` |
| S14 | Warranty claim opened (§12-22) | `warranty.claim_opened` | Customer: APP + WA → SMS. Ops: O05 | `cust.warranty_claim_received` | claim_ref, response_sla_text (config), claim_url | UTILITY | Yes | Immediate · S | `claim:{id}:opened` |
| S15 | Warranty claim status update | `warranty.claim_status_changed` **PROPOSED** | Customer: APP + WA | `cust.warranty_claim_update` | claim_ref, claim_status_label (enum label) | UTILITY | Reg. | Immediate · S | `claim:{id}:status:{status}` |
| S16 | Warranty claim resolved | `warranty.claim_resolved` | Customer: APP + WA → SMS + EMAIL? | `cust.warranty_claim_resolved` | claim_ref, resolution_label (enum label), claim_url | UTILITY | Yes | Immediate · S | `claim:{id}:resolved` |
| S17 | Workshop transfer proposed (§12-10) | `workshop.transfer_requested` | Customer: APP + WA → SMS | `cust.workshop_transfer_proposed` | vehicle_label, booking_ref, approve_url | UTILITY | Yes | Immediate · U | `transfer:{id}` |
| S18 | Pickup scheduled | wstage→`PICKUP_SCHEDULED` | Customer: APP + WA → SMS | `cust.pickup_scheduled` | vehicle_label, pickup_date, pickup_time, booking_ref | UTILITY | Yes | Immediate · S | `booking:{id}:pickup_scheduled:sv{n}` |
| S19 | Vehicle picked up | wstage→`VEHICLE_PICKED_UP` | Customer: APP + WA | `cust.vehicle_picked_up` | vehicle_label, booking_ref, handover_url | UTILITY | Reg. | Immediate · S | `booking:{id}:picked_up` |
| S20 | Workshop delay: parts, overrun, pickup (§12-13/14/15) | `workshop.delayed` **PROPOSED** (reason, new_expected_at) | Customer: APP + WA → SMS. Ops: O03 | `cust.workshop_delay` | vehicle_label, new_expected_time, booking_url | UTILITY | Yes | Immediate · S; max 1 per reason per day | `booking:{id}:wdelay:{reason}:{date}` |
| S21 | Out for delivery | wstage→`OUT_FOR_DELIVERY` | Customer: APP + WA → SMS | `cust.out_for_delivery` | vehicle_label, eta_text, booking_ref, tracking_url | UTILITY | Yes | Immediate · U | `booking:{id}:out_for_delivery` |
| S22 | Vehicle delivered | wstage→`VEHICLE_DELIVERED` | Customer: APP + WA | `cust.vehicle_delivered` | vehicle_label, booking_ref, record_url | UTILITY | Reg. | Immediate · S | `booking:{id}:delivered` |
| S23 | Other workshop stages | wstage→`VEHICLE_AT_WORKSHOP`, `DIAGNOSTICS_IN_PROGRESS`, `REPAIR_APPROVED`, `QUALITY_INSPECTION`, `READY_FOR_DELIVERY` | Customer: APP only (timeline); configurable | `cust.workshop_stage` (APP only) | stage_label, booking_ref | — | — | Immediate | `booking:{id}:wstage:{stage}` |
| S24 | Customer unreachable (§12-24) | `booking.customer_unreachable` **PROPOSED** (mechanic reports at site) | Customer: WA → SMS (no automated voice). Ops: O04 (human call) | `cust.mechanic_waiting` | booking_ref, booking_url | UTILITY | Yes | Immediate · U | `assignment:{id}:waiting` |
| S25 | Support ticket updates | `support.ticket_opened`, `support.ticket_updated` (customer-visible changes only) | Customer: APP + WA + EMAIL? | `cust.support_update` | ticket_ref, ticket_status_label | UTILITY | Reg. | Immediate · S | `ticket:{id}:{status}` |
| S26 | Delivery failure escalation (§12-18/19) | `notification.escalated` **PROPOSED** | Ops: O07 | `ops.alert` | alert_label, booking_ref, console_url | UTILITY | Yes | Immediate | `notification:{id}:escalated` |

Out-of-boundary addresses (§12-25): the "notify me when you launch" request is stored as consent purpose
`LAUNCH_ALERTS`; nothing is sent in MVP.

### 2.5 Ops alerts

Recipients: ops on-call roster (DISPATCHER on shift; FINANCE / ADMIN where stated). `APP` (ops console via the
`ops:dispatch` realtime channel) always; `WA → SMS` to the on-call phone for P1 only, via the generic `ops.alert`
template (alert_label is a fixed enum label, never free text).

| ID | Alert | Trigger | Level |
|---|---|---|---|
| O01 | Booking unassigned / at risk | `booking.assignment_at_risk` | P1 if slot < 2 h, else P2 |
| O02 | Offer rejected or expired | `assignment.rejected`, `assignment.expired` | P1 if slot < 3 h, else P2 |
| O03 | Delay > 30 min / workshop delay | `assignment.delayed`, `workshop.delayed` | P2 |
| O04 | Customer unreachable at site | `booking.customer_unreachable` | P1 |
| O05 | Warranty claim opened | `warranty.claim_opened` | P3 (APP only) |
| O06 | Job overrun (completion not submitted at expected_end + 60 min) | reminder `OPS_JOB_OVERRUN` | P2 |
| O07 | Critical notification undelivered | `notification.escalated` | P1 for critical templates (`mech.job_offered` with slot < 3 h, `mech.job_cancelled`, `mech.job_unassigned`, `mech.job_rescheduled`, `cust.booking_cancelled_by_us`, `cust.assignment_pending`); P2 for `cust.booking_confirmation`; otherwise P3 daily digest |
| O08 | Provider degraded (circuit open) | `notification.provider_circuit_opened` **PROPOSED** | P1 — delivered through channels that do not depend on the failed provider (+ email) |
| O09 | WhatsApp template paused/disabled/rejected/re-categorised | Meta `message_template_status_update` / `template_category_update` webhooks | P2 to ADMIN |
| O10 | Duplicate payment captured (§12-17) | `payment.captured` with `is_duplicate = true` | P2 to FINANCE (APP) |
| O11 | Dispatch/webhook pipeline failing (River discarded jobs) | `notify.*` job discarded | P1 to ADMIN |

### 2.6 Authentication

| ID | Message | Trigger | Channels | Template key | Variables | WA cat. | DLT SMS | Notes |
|---|---|---|---|---|---|---|---|---|
| A01 | Login OTP | Identity API (synchronous, not a domain event; ADR-011) | SMS; WhatsApp authentication template only if the user picks "Send on WhatsApp" and it is enabled | `auth.otp` | code | AUTHENTICATION (TTL 300 s ≤ code expiry) | Yes — category VERIFY (Service-Implicit vs Transactional for a non-bank entity) | A notification + delivery row is recorded for support visibility ("I didn't get the OTP"), with variables `{}` and `rendered_preview` masked. The code is never stored in notification tables or logs. Resend cooldown/rate limits per ADR-011. |

### 2.7 Proposed events and payload requirements (for A3)

**New events (PROPOSED)**

| Event | Aggregate | Emitted by | Minimum payload | Used by |
|---|---|---|---|---|
| `tracking.approach_detected` | assignment | Tracking ingest, at most once per assignment | assignment_id, booking_id, eta_minutes, distance_m | C08 |
| `booking.assignment_at_risk` | booking | Dispatch periodic check | booking_id, level (OPS or CUSTOMER), slot_start, reason | S01, O01 |
| `assignment.delayed` | assignment | Mechanic API (reported) or ETA check (system) | assignment_id, source, new_eta_at, delay_minutes | S05, O03 |
| `booking.customer_unreachable` | booking | Mechanic API | assignment_id, reported_at | S24, O04 |
| `workshop.delayed` | booking (workshop job) | Workshop module | reason (PARTS, REPAIR_OVERRUN, PICKUP), new_expected_at | S20, O03 |
| `warranty.claim_status_changed` | warranty_claim | Warranty | claim_id, from, to | S15 |
| `notification.escalated` | notification | Notifications | notification_id, template_key, booking_id, level | S26, O07 |
| `notification.provider_circuit_opened` / `_closed` | provider | Notifications | provider, channel, failure_rate, since | O08 |
| `communication.consent_changed` | user | Notifications (consent) | channel, purpose, status, source | timeline, audit |

**Payload fields needed on existing ADR-007 events**

| Event | Fields required by notifications |
|---|---|
| `booking.confirmed` | booking_id, customer_id, slot_start, slot_end, schedule_version, confirmed_at |
| `booking.rescheduled` | old_slot_start, new_slot_start, schedule_version, assignment_id (kept or released), actor_role |
| `booking.cancelled` | cancelled_by_role (CUSTOMER, STAFF, SYSTEM), reason_code, affected assignment_id(s), fee_paise |
| `booking.address_changed` | schedule_version, assignment_kept (bool), new_locality |
| `booking.stage_changed`, `workshop.stage_changed` | from, to, assignment_id |
| `assignment.offered` | assignment_id, mechanic_id, expires_at, slot_start |
| `assignment.accepted` | assignment_id, mechanic_id, expected_end_at |
| `assignment.released` | previous_status, reason |
| `estimate.sent`, `estimate.revised` | estimate_id, revision, total_paise, context (DOORSTEP or WORKSHOP) |
| `estimate.decided` | estimate_id, revision, decision, approved_line_count, total_line_count, approved_total_paise |
| `payment.captured` | payment_id, amount_paise, is_duplicate |
| `payment.failed` | attempt_id, flow (CHECKOUT or PAYMENT_LINK) |
| `payment.refunded` | refund_id, amount_paise, stage (CREATED or PROCESSED) — notify on CREATED only |

---

## 3. Reminder scheduling

### 3.1 Policies (defaults; DB-configurable per ADR-014 via `reminder_policies`)

All instants stored as `timestamptz` (UTC). Offsets and windows are evaluated in **Asia/Kolkata** using the IANA tz
database (never a hard-coded +05:30).

| Kind | Audience | Anchor | Default offset | Created when | Skipped at creation if | Fire-time guard (besides PENDING + schedule_version) | Max lateness | Channels |
|---|---|---|---|---|---|---|---|---|
| `CUSTOMER_T24H` | customer | slot_start | −24 h | booking confirmed / rescheduled / address changed | slot_start − confirmed_at ≤ 24 h, or fire_at < now + 2 h (`min_gap_after_confirmation`) | booking active | 2 h | APP + WA → SMS |
| `CUSTOMER_T2H` | customer | slot_start | −2 h | same | fire_at < now + 30 min | booking active; stage < `MECHANIC_ON_THE_WAY` | 20 min | APP + WA → SMS |
| `CUSTOMER_T30M` | customer | slot_start | −30 min | same | fire_at < now + 5 min | booking active; stage < `MECHANIC_ON_THE_WAY` | 10 min | APP + WA → SMS |
| `CUSTOMER_FEEDBACK` | customer | last of `PAYMENT_COMPLETED` / `VEHICLE_DELIVERED` | +2 h | that stage reached | feedback already given | no open complaint/dispute ticket | 24 h | APP + WA |
| `MECHANIC_ACCEPT` | mechanic | offered_at | +50 % of acceptance window | `assignment.offered` | window < 4 min | assignment still PENDING_ACCEPTANCE | 2 min | APP + WA → SMS (+VOICE if enabled) |
| `MECHANIC_UPCOMING` | mechanic | slot_start | −60 min | `assignment.accepted`; recreated on reschedule if the assignment is kept | fire_at < now + 10 min | assignment ACCEPTED and live; stage = `MECHANIC_ASSIGNED` | 15 min | APP + WA → SMS |
| `MECHANIC_COMPLETION` | mechanic | expected_end_at | +15 min | `assignment.accepted` (rebuilt on reschedule) | — | job not yet submitted | 60 min | APP + WA |
| `OPS_JOB_OVERRUN` | ops | expected_end_at | +60 min | `assignment.accepted` | — | job not yet submitted | — | O06 |

`min_gap_after_confirmation` (2 h for T−24h, 30 min for T−2h, 5 min for T−30m) is a refinement over the brief's
"T−24h only if booked > 24 h ahead" that avoids a reminder arriving minutes after the confirmation. Setting it to 0
gives the literal brief behaviour (decision N9).

Quiet hours: customer reminders anchored to working-hour slots (B7: 08:00–19:00) naturally fall inside allowed
windows. If a configuration makes a STANDARD/LOW reminder fall into quiet hours, its `fire_at` is moved **earlier**
to `quiet_start − 30 min` on the previous evening — never later. URGENT kinds ignore quiet hours.

### 3.2 `scheduled_reminders` lifecycle

```
  create (passes lead-time rules)                     create (offset already past / inside suppression gap)
              |                                                     |
              v                                                     v
          PENDING ---- cancel in the same tx as reschedule ---->  SKIPPED (LEAD_TIME_TOO_SHORT; row kept for audit)
              |        / cancel / address change /
              |        assignment change          ----------->  CANCELLED (reason)
              |
     River job runs at fire_at
              |
   +----------+-------------------------------+-----------------------------------+
   | guards pass                              | guard fails                       | job errors until max attempts
   v                                          v                                   v
 FIRED (notification created in same tx)    SKIPPED (VERSION_MISMATCH,          FAILED (River discarded;
                                             STATE_NOT_ELIGIBLE, STALE,          ops alert O11)
                                             NO_CHANNEL, CONSENT_MISSING)
```
All transitions are guarded `UPDATE … WHERE status = 'PENDING'` (ADR-004). `FIRED` means the notification row was
created (or already existed under the same dedupe key); delivery outcome is tracked on the notification.

### 3.3 Fire-time algorithm (`notify.reminder{reminder_id}`)

1. `BEGIN`; `SELECT … FOR UPDATE` the reminder. Status ≠ `PENDING` ⇒ commit, no-op.
2. Load booking (and assignment for mechanic kinds). Guards, in order:
   booking not terminal (cancelled/closed) → `reminder.schedule_version = booking.schedule_version` → for mechanic
   kinds, assignment still live and in the expected status → kind-specific state guard (§3.1) →
   `now ≤ fire_at + max_lateness` and, for pre-slot kinds, `now < slot_start` → at least one consented channel.
3. Any guard fails ⇒ `SKIPPED` with reason. All pass ⇒ build the plan with the shared planner (dedupe key includes
   `schedule_version`), insert the notification + first-wave deliveries + jobs, set `FIRED` and `notification_id`.
   `COMMIT`.
4. Variables are resolved **at fire time** from current state (fresh mechanic name, slot time), never from a
   snapshot taken at scheduling time.

**Why `schedule_version` and not `bookings.version`:** `version` increments on every booking mutation (stage
changes, assignment, notes), which would wrongly skip valid reminders. **PROPOSED** column
`bookings.schedule_version int NOT NULL DEFAULT 1`, incremented only when the slot or service location changes.

### 3.4 Reschedule, cancel and address change — same transaction

```go
// Implemented by A6; called by A3 domain services inside their own transaction.
type ReminderScheduler interface {
	// Cancels every PENDING reminder of the booking (rows + River jobs via JobCancelTx) and creates the
	// default set for the booking's current schedule, including mechanic kinds if an assignment is kept.
	ReplaceBookingReminders(ctx context.Context, tx pgx.Tx, b BookingSchedule, reason CancelReason) error
	CancelBookingReminders(ctx context.Context, tx pgx.Tx, bookingID uuid.UUID, reason CancelReason) error
	ScheduleAssignmentReminders(ctx context.Context, tx pgx.Tx, a AssignmentSchedule) error
	CancelAssignmentReminders(ctx context.Context, tx pgx.Tx, assignmentID uuid.UUID, kinds []ReminderKind, reason CancelReason) error
	ScheduleFollowUp(ctx context.Context, tx pgx.Tx, bookingID uuid.UUID, kind ReminderKind, anchor time.Time) error
}
```

| Domain change (A3 service, one transaction) | Scheduler call |
|---|---|
| Booking confirmed | `ReplaceBookingReminders(CREATED)` — customer kinds |
| Booking rescheduled (`schedule_version++`) | `ReplaceBookingReminders(RESCHEDULED)` — customer kinds; mechanic kinds recreated if the assignment is kept, else cancelled |
| Address changed (`schedule_version++`) | `ReplaceBookingReminders(ADDRESS_CHANGED)` |
| Booking cancelled | `CancelBookingReminders(BOOKING_CANCELLED)` — customer **and** mechanic kinds |
| Assignment offered | `ScheduleAssignmentReminders` → `MECHANIC_ACCEPT` |
| Assignment accepted | cancel `MECHANIC_ACCEPT`; schedule `MECHANIC_UPCOMING`, `MECHANIC_COMPLETION`, `OPS_JOB_OVERRUN` |
| Assignment rejected / expired / released | `CancelAssignmentReminders(ASSIGNMENT_ENDED)` — all kinds of that assignment |
| Job submitted | cancel `MECHANIC_COMPLETION`, `OPS_JOB_OVERRUN` |
| Stage `PAYMENT_COMPLETED` / `VEHICLE_DELIVERED` | `ScheduleFollowUp(CUSTOMER_FEEDBACK)` |

**Scenario 20 (reminder fires after cancellation) — three independent defences:**
1. `JobCancelTx` in the cancelling transaction (River cancels queued jobs immediately; a running job is marked for
   cancellation).
2. Row status check under `FOR UPDATE` at fire time (`CANCELLED` ⇒ no-op).
3. `schedule_version` + booking-state guard; and the dedupe key includes `schedule_version`, so even a duplicate
   fire cannot send twice.

### 3.5 Late-booking examples (default policy)

| Confirmed with lead time | T−24h | T−2h | T−30m |
|---|---|---|---|
| 3 days | sent | sent | sent |
| 26 h | sent (2 h after confirmation) | sent | sent |
| 25 h | skipped (would fire 1 h after confirmation, inside the 2 h gap) | sent | sent |
| 5 h | skipped | sent | sent |
| 2 h 20 min | skipped | skipped (20 min after confirmation, inside the 30 min gap) | sent |
| 40 min | skipped | skipped | sent (10 min after confirmation) |
| 25 min (ops-created inside the cut-off) | skipped | skipped | skipped — confirmation message only |

Skipped rows are stored as `SKIPPED (LEAD_TIME_TOO_SHORT)` so ops can see why no reminder was sent.

---

## 4. Reliability

### 4.1 Retry policy

Implemented with River's per-worker `NextRetry` and `Timeout`; ±20 % jitter. Retries stop at the notification's
`expires_at`. `RATE_LIMITED` uses `river.JobSnooze(RetryAfter or 30–60 s)` so it does not consume attempts.

| Job / channel | Timeout per attempt | Max attempts | Backoff after attempt 1, 2, 3 … | On exhaustion |
|---|---|---|---|---|
| `notify.dispatch` | 30 s | 10 | 5 s, 15 s, 1 m, 2 m, 5 m, 10 m, 20 m, 30 m, 1 h | discarded ⇒ DEAD, O11 |
| `notify.reminder` | 30 s | 5 | 10 s, 30 s, 1 m, 2 m | reminder `FAILED`, O11 |
| WhatsApp send | 10 s HTTP | 4 | 15 s, 1 m, 3 m | delivery `FAILED` ⇒ SMS |
| SMS primary | 10 s | 4 | 15 s, 1 m, 3 m | `FAILED` ⇒ secondary SMS slot if configured, else escalate |
| SMS secondary | 10 s | 3 | 15 s, 1 m | `FAILED` ⇒ escalate |
| Voice API request | 15 s | 3 (API errors only) | 30 s, 2 m | `FAILED` ⇒ ops |
| Voice unanswered (busy / no-answer) | — | 1 redial (`voice_max_redials`, hard cap 2) | 5 min | `FAILED (NO_ANSWER)` ⇒ ops if critical |
| Email | 15 s | 5 | 1 m, 5 m, 15 m, 1 h | `FAILED` (no fallback) |
| `notify.webhook` | 30 s | 10 | as dispatch | DEAD; raw event kept for replay |
| OTP (synchronous) | 5 s | 1 per request; user resend after ADR-011 cooldown | — | error shown in UI; "Send on WhatsApp" if enabled |

### 4.2 Error taxonomy

| Class | Retry same channel? | Fallback | Examples (provider codes) |
|---|---|---|---|
| `RETRYABLE` | yes, backoff | after exhaustion | connect/DNS failure before the request was written; HTTP 5xx; WhatsApp `131000` (unknown error) |
| `RATE_LIMITED` | yes, snooze | if expiry is near | WhatsApp `130429` (throughput), `131056` (same recipient too fast), `80007` (WABA rate limit); Exotel HTTP 429 |
| `AMBIGUOUS` | no blind retry — reconcile (§4.4) | after reconcile window | client timeout or connection reset after the request body was sent |
| `RECIPIENT_INVALID` | no | escalate (all phone channels will fail) | malformed number; WhatsApp `131009` on `to`; MSG91 invalid-number code (VERIFY list) |
| `RECIPIENT_UNREACHABLE` | no | immediate | WhatsApp `131026` (not a WhatsApp user, old client, terms not accepted); SMS DLR failed (e.g. absent subscriber); voice busy/no-answer (limited redial) |
| `RECIPIENT_OPTED_OUT` | no; record consent withdrawal | other consented channel | STOP keyword; WhatsApp `131050` (marketing opt-out — not used in MVP) |
| `TEMPLATE_INVALID` | no | immediate + O09 | WhatsApp `132000` (param count), `132001` (template missing/not approved), `132015` (paused), `132016` (disabled); SMS DLT content mismatch (MSG91 status `16`/`25` "Rejected" — VERIFY reason codes) |
| `POLICY_BLOCKED` | no | immediate | WhatsApp `131049` (ecosystem engagement), `131048` (spam rate limit); MSG91 `9` NDNC (promotional only) |
| `PROVIDER_ACCOUNT` | no; opens circuit | immediate + O08 (P1) | HTTP 401/403; WhatsApp `131042` (billing), `368` / `131031` (account restricted), `133010` (number not registered); MSG91 balance/auth errors (VERIFY codes) |
| `INTERNAL` | no | — | variable validation or render failure ⇒ DEAD + O11 (a bug, never a provider problem) |

Source for WhatsApp codes: <https://developers.facebook.com/docs/whatsapp/cloud-api/support/error-codes>.

### 4.3 Idempotency and dedupe

| Layer | Mechanism |
|---|---|
| Event → dispatch | River `notify.dispatch` unique by args (`event_id`). River's default unique states exclude `cancelled`/`discarded`, so a replay after a discard is allowed; `notification_event_receipts(event_id)` PK records processing. |
| Notification | `notifications.dedupe_key UNIQUE`; insert `ON CONFLICT DO NOTHING`. Authoritative even after River prunes completed jobs. |
| Delivery | `UNIQUE (notification_id, channel, provider, manual_retry_no)`; River `notify.deliver` unique by `delivery_id`. |
| Reminder | Partial `UNIQUE (booking_id, kind, recipient_user_id) WHERE status = 'PENDING'`; River unique by `reminder_id`; dedupe key includes `schedule_version`. |
| Provider correlation | WhatsApp `biz_opaque_callback_data = delivery_id` (echoed in status webhooks); Exotel signed `StatusCallback` URL carrying `delivery_id` (+ `CustomField`); MSG91 — VERIFY whether the Flow API accepts a client reference echoed in the DLR webhook (the OTP webhook documents `CRQID`). |
| Webhooks | `provider_webhook_events UNIQUE (provider, dedupe_key)` with dedupe_key = SHA-256 of the raw body (Meta retries for up to 7 days and may duplicate); status application is monotonic, so re-applying is harmless. |
| Ops actions | `Idempotency-Key` (ADR-009). |
| Provider-side | No request idempotency key is documented for Meta Cloud API, MSG91 Flow or Exotel calls (VERIFY) — hence §4.4. |

### 4.4 Provider timeout handling

- Adapters use an HTTP client with a 3 s connect timeout and the per-channel total above. **No HTTP-level retries
  inside adapters**; River owns retries.
- Adapters distinguish "request never sent" (`RETRYABLE`) from "sent, no response" (`AMBIGUOUS`).
- `AMBIGUOUS`: delivery stays `SENDING` with `ambiguous_at`; snooze 2 min; then if a webhook matched by correlation
  id has arrived ⇒ adopt its provider id and status; otherwise WhatsApp/SMS/email are re-sent **once** (a rare
  duplicate of a transactional message is less harmful than a missed cancellation). **Voice is never auto-redialled
  on ambiguity**: wait for the status callback up to 10 min, then raise an ops alert if the call was critical.
- The crash window between provider acceptance and our `ACCEPTED` commit is covered the same way by
  `notify.reconcile`.

### 4.5 Circuit breaker and fallback

**Provider health (`notify.provider_health`, every 60 s, 5-min window per provider):** counts adapter outcomes of
classes `RETRYABLE`, `AMBIGUOUS`, `PROVIDER_ACCOUNT` (recipient-level failures excluded).
`OPEN` when ≥ 10 attempts and ≥ 50 % failing, or on any `PROVIDER_ACCOUNT` error → `HALF_OPEN` after 2 min
(1 in 5 sends used as probes) → `CLOSED` after 5 consecutive successes. State stored in `provider_health`; transitions
emit `notification.provider_circuit_opened/_closed`.

- **WhatsApp OPEN** ⇒ new chains start at SMS; in-flight WhatsApp deliveries still fall back by their timers.
- **SMS primary OPEN** (scenario 19) ⇒ secondary SMS provider slot (`SMS_SECONDARY_PROVIDER`; adapter TBD, decision
  N3) + O08 P1. If no secondary or it is also OPEN ⇒ SMS deliveries `FAILED`; customers still get APP (and WA where
  opted in); critical mechanic messages go to VOICE (if enabled) + O07 P1.

| From | Condition | To | When |
|---|---|---|---|
| WA | synchronous permanent error or `failed` webhook | SMS | immediately |
| WA | not `delivered`/`read` within window | SMS | U 3 min · S 10 min · L 30 min (L has no SMS step by default) |
| WA | template paused/disabled/re-categorised | SMS + O09 | immediately |
| SMS primary | retries exhausted or circuit OPEN | SMS secondary | immediately |
| SMS (mechanic, critical) | `FAILED` DLR | VOICE (if consented, within voice hours) + O07 | immediately |
| APP (mechanic APP-first, e.g. M10) | not READ in app | WA → SMS | 2 min |
| Any chain exhausted, critical template | — | `notification.escalated` ⇒ O07 | immediately |

WhatsApp delivered late after the SMS fallback was sent ⇒ no further action (notification `DELIVERED` once).
An SMS with no final DLR by the SMS TTL (default 6 h; VERIFY operator behaviour) ⇒ `EXPIRED`.

### 4.6 Dead-letter and escalation

- **`DEAD`** = our pipeline could not process (River job discarded after max attempts, render bug, misconfiguration).
  **`FAILED`** = provider or recipient said no after every applicable step. **`EXPIRED`** = no longer relevant.
- River discarded jobs remain queryable; the reconciler marks the matching delivery/notification `DEAD` and raises
  O11. Raw webhook bodies stay in `provider_webhook_events` for replay.
- Escalation levels: **P1** = ops console banner requiring acknowledgement + `WA → SMS` to the on-call phone;
  **P2** = ops queue with acknowledgement SLA (business value); **P3** = daily digest.

### 4.7 Ops console (A5 builds the UI; A6 provides the APIs)

| View | Content | Actions |
|---|---|---|
| Failures inbox | `FAILED`/`DEAD`/`EXPIRED` unresolved notifications; filters: date, channel, provider, template, booking ref, error class, level | retry, resend via channel, mark resolved, bulk retry (ADMIN) |
| Booking communication history | Every notification for a booking with per-channel status timeline (queued → sent → delivered → read/failed), template key + version, provider ids, rendered preview, reminders with status and reason, consent snapshot | resend, cancel pending, replay event |
| Provider health | Circuit state, last-hour delivery/failure rates per provider, WhatsApp template statuses | — (config changes are ADMIN) |
| Templates | Registry, provider status, active version, DRAFT flag | ADMIN activates/deactivates bindings |
| Inbound WhatsApp | STOP/START and other inbound texts for support follow-up | link to booking/ticket |
| Sandbox outbox (non-prod) | Everything sandbox adapters "sent", labelled "SANDBOX — not delivered" | — |

Recipient phone numbers are masked (last 4 digits) in lists; SUPPORT_AGENT/ADMIN can reveal with an audited action.

**Proposed endpoints (A3 owns the OpenAPI contract):**
`GET /v1/ops/notifications` · `GET /v1/ops/bookings/{id}/communications` ·
`POST /v1/ops/notification-deliveries/{id}/retry` · `POST /v1/ops/notifications/{id}/resend` ·
`POST /v1/ops/notifications/{id}/resolve` · `POST /v1/ops/notifications/{id}/cancel` ·
`POST /v1/ops/domain-events/{id}/replay-notifications` · `POST /v1/ops/notifications/bulk-retry` ·
`GET /v1/ops/notification-providers/health` · `GET|PUT /v1/ops/notification-templates` ·
`GET|PUT /v1/ops/reminder-policies` · `GET /v1/ops/inbound-messages` ·
`GET /v1/me/notifications` · `POST /v1/me/notifications/{id}/read` · `GET|PUT /v1/me/communication-preferences` ·
`GET /v1/mechanic/notifications` · `POST /v1/mechanic/notifications/{id}/ack` · `GET|PUT /v1/mechanic/communication-preferences` ·
`GET|POST /v1/webhooks/whatsapp/meta` · `POST /v1/webhooks/sms/msg91/{secret}` · `POST /v1/webhooks/voice/exotel`.

---

## 5. Consent and compliance (India)

### 5.1 Consent model

Purposes: `SERVICE_UPDATES` (booking, job, payment, warranty, support — transactional/service), `PROMOTIONAL`
(offers, tips — not sent in MVP), `LAUNCH_ALERTS` (serviceability waitlist — not sent in MVP). Channels:
`WHATSAPP`, `SMS`, `VOICE`, `EMAIL`. In-app needs no separate consent (part of the service); non-critical in-app
items can be muted.

| Audience / purpose | SMS | WhatsApp | Voice | Email |
|---|---|---|---|---|
| Customer · SERVICE_UPDATES | Basis `SERVICE_RELATIONSHIP`, recorded at first booking (VERIFY with counsel: TCCCPR service-implicit + DPDP basis). Non-critical SMS can be muted in settings; OTP, confirmation, cancellation, payment and refund messages cannot. | **Explicit opt-in required** (Meta policy) | Not used in MVP | Opt-in when an email is added and verified |
| Customer · PROMOTIONAL | Explicit, separate, unticked; not used in MVP | Same | Never automated | Same |
| Mechanic / staff · SERVICE_UPDATES | Onboarding agreement (admin-recorded, document version) | Onboarding agreement; can be switched off in-app (SMS remains) | **Explicit opt-in** in the mechanic app, default OFF | Optional |

Consent records are append-only; current state = latest record per (subject, channel, purpose). Evaluated at
dispatch and again at deliver time; withdrawal takes effect immediately.

### 5.2 WhatsApp opt-in — capture points and text (DRAFT, legal review B11)

Meta requires that the opt-in clearly states the person is opting in to receive messages and names the business
(<https://developers.facebook.com/docs/whatsapp/overview/getting-opt-in>). Capture points, unticked by default and
requiring an affirmative action, storing `consent_text_version`:
1. After OTP login (first time): toggle "Get updates on WhatsApp".
2. Booking review step (step 10/11) if the customer has not decided yet.
3. Profile → Communication preferences (change any time).

Draft texts:
- **Customer WhatsApp (service):** "Send me booking confirmations, reminders and service updates from GroomyGaadi
  on WhatsApp at +91 ••••••4321. I can turn this off anytime in Settings or by replying STOP."
- **Customer promotional (separate, unticked, unused in MVP):** "Also send me offers and car-care tips from
  GroomyGaadi on WhatsApp and SMS. I can opt out anytime."
- **Mechanic onboarding (admin records):** "I agree to receive job assignments, schedule changes and reminders from
  GroomyGaadi by WhatsApp, SMS and in-app notifications. Automated voice calls for urgent changes only if I turn
  them on in the app."

Without WhatsApp opt-in, customers receive `APP + SMS`.

### 5.3 STOP / opt-out handling

- **WhatsApp inbound** (`messages` webhook, signature-verified): trimmed, case-insensitive exact match on `STOP`,
  `UNSUBSCRIBE`, `STOP ALL`, `OPT OUT` ⇒ record `WITHDRAWN` (WHATSAPP, SERVICE_UPDATES and PROMOTIONAL, source
  `WHATSAPP_KEYWORD`), then one reply inside the open customer-service window: "You will no longer receive WhatsApp
  messages from GroomyGaadi. Booking updates will continue by SMS. Reply START to turn WhatsApp updates back on."
  `START` ⇒ `GRANTED`. Kannada/Hindi keywords are future work.
- **Meta `user_preferences` webhook** (marketing stop/resume) and error `131050` ⇒ PROMOTIONAL WhatsApp withdrawn.
- **Other inbound WhatsApp text:** no chatbot in MVP. At most one auto-reply per number per 24 h: "This number sends
  automated updates. For help, open your booking or contact GroomyGaadi support: {support_url}." Stored in
  `inbound_messages` for support (decision N12).
- **SMS:** service headers are generally not reply-capable; opt-out via app settings or support. VERIFY whether the
  TCCCPR Second Amendment 2025 requires an opt-out mechanism/text in service messages; if so, add it to the SMS
  templates before registration.
- **Voice:** mechanic app toggle; support can record a withdrawal on request.
- Never send WhatsApp after withdrawal. Critical customer messages continue by SMS on the service-relationship basis.

### 5.4 TRAI / DLT requirements for SMS (and commercial voice)

Under the TCCCPR 2018 framework (regulations: <https://www.trai.gov.in/release-publication/regulations>):
1. **Principal Entity (PE) registration** of GroomyGaadi's legal entity on an access provider's DLT portal.
2. **Header (sender ID)** registration. VERIFY the allowed format for service headers and the header-type
   identification introduced by the TCCCPR (Second Amendment) Regulations, 2025 (summary:
   <https://www.jsalaw.com/wp-content/uploads/2025/02/JSA-Prism-Telecommunications_February-2025_TCCCPR-amendments.Final_.pdf>).
3. **Content template** registration for every SMS, with `{#var#}` placeholders and a category. Our transactional
   messages are drafted as **Service-Implicit**; the OTP category for a non-bank entity is VERIFY. Content must match
   the registered template exactly apart from variables, or operator scrubbing rejects it.
4. **Template ID per send**: MSG91 maps its template to the DLT template ID and sender ID (MSG91 variables are
   `##name##`, DLT uses `{#var#}`) — <https://msg91.com/help/dlt-registration-in-india/map-approved-dlt-template-id-with-respective-flow-id-on-msg91-panel>.
5. **URL / callback-number whitelisting**: since TRAI's direction of 20 Aug 2024, messages containing URLs, APKs, OTT
   links or callback numbers that are not whitelisted are not delivered; a template cannot be linked to multiple
   headers; wrong-category templates are blacklisted; message traceability (telemarketer chain) is mandatory
   (<https://trai.gov.in/sites/default/files/2024-10/PR_No.53of2024.pdf>). ⇒ Whitelist the `APP_BASE_URL` domain
   (B1); do not use unregistered shorteners (MSG91 `short_url=0`).
6. **Variable pre-tagging**: TRAI's direction of 18 Nov 2025 requires each variable to be tagged by purpose at
   registration (e.g. `#url#`), with a 60-day window after which non-compliant templates are rejected
   (<https://www.trai.gov.in/sites/default/files/2025-11/PR_No.133_of_2025.PDF>). Our drafts mark link variables
   `{#url#}`. VERIFY the exact tag vocabulary on the operator portal.
7. **Charset and length**: English templates use GSM-7 only ("Rs", not "₹", which forces Unicode); 160 characters
   per single segment; Unicode (Kannada/Hindi) is 70 per segment. Per-variable length cap commonly cited as
   30 characters — VERIFY; the renderer enforces each variable's `max_len` from template metadata.
8. Never put promotional content (upsell lines) into service templates — category misuse leads to blacklisting.
9. Promotional time windows and DND scrubbing apply to promotional traffic only — VERIFY; not used in MVP.
10. **Commercial voice calls**: the 2025 amendment requires commercial communication from registered headers /
    special numbering series — 140-series for promotional, 1600-series for service and transactional calls; ordinary
    10-digit numbers are not to be used. VERIFY applicability to our automated calls to mechanics and to masked
    customer–mechanic bridged calls, and how Exotel provisions a compliant caller ID.

### 5.5 Quiet hours (Asia/Kolkata; configurable)

| Class | External messages allowed | Outside the window |
|---|---|---|
| URGENT | any time | send |
| STANDARD | 08:00–21:00 | defer to 08:00 (`JobSnooze`); if it expires first ⇒ `EXPIRED` (in-app already delivered) |
| LOW | 10:00–20:00 | defer |
| Voice — urgent (mechanic) | 08:00–20:00 | no automated call; ops P1 alert for a human call if critical |
| Voice — non-urgent (upcoming job) | 09:00–19:00 | skip |

In-app is never deferred.

### 5.6 Voice limits (defaults; configurable)

- Audience: mechanics and on-call ops only. **No automated calls to customers in MVP** (would need A0 + legal
  approval and explicit voice consent).
- Allowed purposes: assignment announcement (M01 urgent, M07), urgent schedule change (M09 within 4 h), upcoming job
  (M08, off by default).
- Max automated calls per mechanic per assignment: **3**; per mechanic per day: **6**; minimum gap to the same
  mechanic: **10 min**.
- Unanswered (busy/no-answer): at most **1 redial** after 5 min (hard cap 2); no redial if the mechanic has meanwhile
  opened the job in-app or read the WhatsApp message.
- Content: static TTS per Exotel flow, no customer PII, `CallType=trans`, registered ExoPhone caller ID.
- Global voice kill switch and per-mechanic disable in ops. Every call is a delivery row with status.

### 5.7 DPDP Act 2023 notes

- **Purpose limitation:** contact data is used for SERVICE_UPDATES only within the booking/job lifecycle; no reuse
  for marketing without PROMOTIONAL consent.
- **Notice:** the privacy policy lists processors (Meta WhatsApp, MSG91, Exotel, email provider) — B11.
- **Minimisation:** minimal variables; no customer PII in mechanic external messages or voice; OTP never logged.
- **Retention (proposed defaults — confirm under B11 / PRD §4):**

| Data | Keep | Then |
|---|---|---|
| Notification + delivery metadata (template key, statuses, timestamps, provider ids) | 3 years | delete |
| `variables`, `rendered_preview`, `to_address` | 180 days | redact (`variables = {}`, address masked to last 4; `to_address_hash` kept) |
| `provider_webhook_events` raw bodies | 90 days | delete |
| `inbound_messages` text | 90 days | delete |
| `communication_consents` | account lifetime + period required as evidence — VERIFY | anonymise |
| `scheduled_reminders` | 1 year | delete |
| `sandbox_outbox` (non-prod) | 30 days | delete |

- **Data principal rights:** export includes communication history and consents; erasure anonymises recipient
  fields and variables; consent/withdrawal evidence retained as legally required (VERIFY).
- **Cross-border:** WhatsApp Cloud API is hosted by Meta and data may be processed outside India — VERIFY against
  DPDP Act s.16 and any notified restrictions. Prefer Exotel's Mumbai endpoint (`api.in.exotel.com`).
- **DPDP Rules, 2025** (notified Nov 2025, phased commencement) — VERIFY notice format, withdrawal-as-easy-as-consent,
  breach notification and retention/erasure duties and their commencement dates with counsel.

---

## 6. Provider adapter interfaces (Go, design only)

Package `services/api/internal/providers`. Adapters are selected by env (ADR-012) and never retry internally.

### 6.1 Common types and errors

```go
package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/netip"
	"net/url"
	"time"
)

// E164 is a validated phone number, e.g. "+919812345678". Adapters convert to provider formats.
type E164 string

type Channel string

const (
	ChannelWhatsApp Channel = "WHATSAPP"
	ChannelSMS      Channel = "SMS"
	ChannelVoice    Channel = "VOICE"
	ChannelEmail    Channel = "EMAIL"
)

// SendResult is returned only when the provider accepted the request (not "delivered").
type SendResult struct {
	Provider          string          // "meta_wa", "msg91", "sms_secondary", "exotel", "smtp", "sandbox"
	ProviderMessageID string          // wamid / MSG91 request id / Exotel CallSid
	AcceptedAt        time.Time
	Sandbox           bool            // true only for sandbox adapters (ADR-012)
	Raw               json.RawMessage // provider response with secrets and PII removed
}

type ErrorClass string

const (
	ErrRetryable            ErrorClass = "RETRYABLE"
	ErrRateLimited          ErrorClass = "RATE_LIMITED"
	ErrAmbiguous            ErrorClass = "AMBIGUOUS" // request sent, outcome unknown
	ErrRecipientInvalid     ErrorClass = "RECIPIENT_INVALID"
	ErrRecipientUnreachable ErrorClass = "RECIPIENT_UNREACHABLE"
	ErrRecipientOptedOut    ErrorClass = "RECIPIENT_OPTED_OUT"
	ErrTemplateInvalid      ErrorClass = "TEMPLATE_INVALID"
	ErrPolicyBlocked        ErrorClass = "POLICY_BLOCKED"
	ErrProviderAccount      ErrorClass = "PROVIDER_ACCOUNT"
)

// ProviderError is the only error type adapters return for provider outcomes.
type ProviderError struct {
	Class      ErrorClass
	Provider   string
	Code       string        // provider code as text, e.g. "131026", "429"
	Message    string        // sanitised: never message content or phone numbers
	RetryAfter time.Duration // zero when the provider gave no hint
	Cause      error
}

func (e *ProviderError) Error() string
func (e *ProviderError) Unwrap() error
func (e *ProviderError) Retryable() bool   // RETRYABLE or RATE_LIMITED
func (e *ProviderError) FallbackNow() bool // every permanent class

// TemplateVar: Name is used by named-parameter providers; slice order is kept for positional ones.
type TemplateVar struct {
	Name  string
	Value string
}
```

### 6.2 Channel interfaces

```go
// ---- SMS ----
type SMSMessage struct {
	To                 E164
	SenderID           string        // DLT-registered header
	DLTTemplateID      string        // DLT content template id (evidence; sent where the provider requires it)
	ProviderTemplateID string        // MSG91 template (flow) id mapped to the DLT template
	Vars               []TemplateVar // must match the registered template exactly
	Unicode            bool          // false for English GSM-7 templates
	CorrelationID      string        // notification_deliveries.id
}

type SMSSender interface {
	Name() string
	Send(ctx context.Context, m SMSMessage) (SendResult, error)
}

// ---- OTP ----
type OTPMessage struct {
	To            E164
	Code          string        // generated and verified by Identity (ADR-011); never logged
	TTL           time.Duration // shown in copy; a WhatsApp template TTL must be <= this
	Channel       Channel       // ChannelSMS (default) or ChannelWhatsApp (authentication template)
	TemplateRef   string        // MSG91 template id or WhatsApp template name
	CorrelationID string
}

// OTPSender only delivers codes; it never generates or verifies them (ADR-011).
type OTPSender interface {
	SendOTP(ctx context.Context, m OTPMessage) (SendResult, error)
}

// ---- WhatsApp ----
type WAHeaderKind string // "TEXT", "IMAGE", "DOCUMENT", "VIDEO"

type WAHeader struct {
	Kind     WAHeaderKind
	Text     *TemplateVar // TEXT header parameter
	MediaID  string       // previously uploaded media id, or
	MediaURL string       // HTTPS link Meta fetches (short-lived presigned GET, ADR-013)
	Filename string       // DOCUMENT only, e.g. "GG-Invoice-000123.pdf"
}

type WAButtonParam struct {
	Index   int    // button position in the approved template
	SubType string // "url" (dynamic suffix), "quick_reply" (payload), "copy_code" (authentication)
	Value   string
}

type WATemplateMessage struct {
	To            E164
	TemplateName  string        // approved name, e.g. "gg_cust_booking_confirmation_v1"
	LanguageCode  string        // must equal the approved template's language
	Header        *WAHeader     // optional
	Body          []TemplateVar // named parameters (parameter_format = named)
	Buttons       []WAButtonParam
	CorrelationID string        // sent as biz_opaque_callback_data, echoed in status webhooks
}

type WhatsAppSender interface {
	Name() string
	SendTemplate(ctx context.Context, m WATemplateMessage) (SendResult, error)
	// SendSessionText is only for replies inside an open customer-service window (the user wrote to us):
	// STOP/START confirmations and the inbound auto-reply. Never for proactive messages.
	SendSessionText(ctx context.Context, to E164, body, correlationID string) (SendResult, error)
}

// ---- Voice ----
type VoiceCallRequest struct {
	To                E164
	CallerID          string        // registered ExoPhone
	FlowID            string        // Exotel app/flow id with static TTS (or IVR)
	TimeLimit         time.Duration // hard cap on call length
	RingTimeout       time.Duration // treat as no-answer after this
	StatusCallbackURL string        // carries delivery id + HMAC token
	CorrelationID     string        // also sent as CustomField
}

type VoiceCaller interface {
	Name() string
	StartFlowCall(ctx context.Context, r VoiceCallRequest) (SendResult, error)
	// CallStatus is used by the reconciler when a status callback is missing.
	CallStatus(ctx context.Context, providerCallID string) (StatusUpdate, error)
}

// CallBridge (optional, S3) connects mechanic and customer through a virtual number so neither sees the
// other's number (ADR-011). Allowed only while the assignment is ACCEPTED.
type CallBridge interface {
	Connect(ctx context.Context, from, to E164, callerID string, maxDuration time.Duration, correlationID string) (SendResult, error)
}

// ---- Email ----
type EmailAttachment struct {
	Filename    string
	ContentType string
	Content     []byte
}

type EmailMessage struct {
	To            string
	Subject       string
	TextBody      string
	HTMLBody      string
	Attachments   []EmailAttachment // e.g. invoice PDF
	CorrelationID string            // sent as a custom header
}

type EmailSender interface {
	Name() string
	Send(ctx context.Context, m EmailMessage) (SendResult, error)
}
```

### 6.3 Webhook parsing

```go
type DeliveryState string

const (
	StateSent      DeliveryState = "SENT"
	StateDelivered DeliveryState = "DELIVERED"
	StateRead      DeliveryState = "READ"
	StateFailed    DeliveryState = "FAILED"
)

type WebhookRequest struct {
	Method     string
	Path       string
	Query      url.Values
	Header     http.Header
	Body       []byte // raw bytes exactly as received; signatures are computed over these
	RemoteAddr netip.Addr
	ReceivedAt time.Time
}

type StatusUpdate struct {
	Provider            string
	ProviderMessageID   string
	CorrelationID       string // biz_opaque_callback_data or signed callback query, when present
	State               DeliveryState
	OccurredAt          time.Time
	ErrorClass          ErrorClass // set when State == StateFailed
	ErrorCode           string
	ErrorDetail         string     // sanitised
	ProviderRecipientID string     // WhatsApp business-scoped user id (BSUID), when present
	PricingCategory     string     // WhatsApp pricing.category, when present
}

type InboundMessage struct {
	Provider          string
	From              E164   // may be empty when only a BSUID is provided
	ProviderUserID    string // WhatsApp BSUID
	ProviderMessageID string
	Text              string
	ReceivedAt        time.Time
}

type TemplateEvent struct {
	Provider, TemplateName, Language, NewStatus, NewCategory, Reason string
}

type PreferenceEvent struct {
	Provider       string
	From           E164
	ProviderUserID string
	Category       string // e.g. "marketing"
	OptedOut       bool
}

type ParsedWebhook struct {
	DedupeKey        string // stable per HTTP delivery, e.g. hex(sha256(body))
	Statuses         []StatusUpdate
	Inbound          []InboundMessage
	TemplateEvents   []TemplateEvent
	PreferenceEvents []PreferenceEvent
}

// DeliveryStatusParser authenticates and parses one provider's webhooks.
// Verify must run on the raw body before any JSON decoding and use constant-time comparison.
type DeliveryStatusParser interface {
	Provider() string
	Verify(r WebhookRequest) error
	Parse(r WebhookRequest) (ParsedWebhook, error)
}

// SubscriptionHandshaker is implemented by providers with a GET verification handshake (Meta).
type SubscriptionHandshaker interface {
	Handshake(q url.Values) (challenge string, ok bool)
}
```

### 6.4 Meta WhatsApp Cloud API mapping

| Concern | Design | Source |
|---|---|---|
| Send | `POST https://graph.facebook.com/{WA_GRAPH_API_VERSION}/{WA_PHONE_NUMBER_ID}/messages`, Bearer system-user token; body `messaging_product: "whatsapp"`, `type: "template"`, `template{name, language{code}, components[]}` with header/body/button parameters | [Template fundamentals](https://developers.facebook.com/docs/whatsapp/business-management-api/message-templates) |
| Message id | wamid from the send response (`messages[0].id`) — VERIFY response shape in the Messages API reference | — |
| Parameters | Templates created with `parameter_format: "named"`; send `parameter_name` per value | Template fundamentals |
| Categories | `UTILITY`, `AUTHENTICATION`, `MARKETING`; category affects pricing; Meta may re-categorise (`template_category_update` webhook) | Template fundamentals; [webhooks](https://developers.facebook.com/docs/whatsapp/cloud-api/guides/set-up-webhooks) |
| Template status | Only `APPROVED` can be sent; `PAUSED`/`DISABLED` cannot; status via `message_template_status_update` webhook or `GET /{TEMPLATE_ID}?fields=status` | Template fundamentals |
| TTL | `message_send_ttl_seconds` per template: utility 30 s–12 h, authentication 30 s–15 min; undelivered after TTL ⇒ dropped (we then mark `EXPIRED`) | [Meta Business Help Center](https://www.facebook.com/business/help/1305007343713790) |
| Correlation | `biz_opaque_callback_data = delivery_id`, echoed in status webhooks | [Status webhook reference](https://developers.facebook.com/docs/whatsapp/cloud-api/webhooks/reference/messages/status) |
| Webhook GET handshake | `hub.mode=subscribe`, compare `hub.verify_token` with `WA_VERIFY_TOKEN` (constant time) ⇒ 200 + `hub.challenge`; otherwise 403 | [Create a webhook endpoint](https://developers.facebook.com/docs/whatsapp/webhooks/create-webhook-endpoint) |
| Webhook POST auth | `X-Hub-Signature-256: sha256=<HMAC-SHA256(app secret, raw body)>`; constant-time compare; reject otherwise | Create a webhook endpoint |
| Retries / duplicates | Non-200 responses retried with decreasing frequency for up to 7 days; duplicates possible ⇒ dedupe | Create a webhook endpoint; webhooks overview |
| Batching / size | Up to 1000 updates per POST (not guaranteed); payload up to 3 MB | Same |
| Statuses | `sent`, `delivered`, `read`, `failed` (`played` is for voice messages — unused); `read` may arrive without `delivered` | Status webhook reference |
| Identity | Business-scoped user id (`user_id` / `recipient_user_id`); `wa_id` may be omitted for users with usernames ⇒ store BSUID on deliveries and inbound | Webhooks overview; status reference |
| Ordering | Delivery order of a series is not guaranteed ⇒ relevance/supersede guards at deliver time | Template fundamentals |
| Fields to subscribe | `messages`, `message_template_status_update`, `message_template_quality_update`, `template_category_update`, `user_preferences`, `account_alerts` | Webhooks overview |
| Errors | §4.2 mapping | [Error codes](https://developers.facebook.com/docs/whatsapp/cloud-api/support/error-codes) |
| Pricing | Per-message pricing; the status reference notes utility messages inside an open service window are billable from 1 Oct 2026 — VERIFY current India rates (cost input, not a design blocker) | Status webhook reference |
| API version | Pinned via `WA_GRAPH_API_VERSION`; upgrade per Meta's versioning schedule — VERIFY current supported versions at build time | — |
| Hardening (S6) | Optional mTLS for webhooks | Create a webhook endpoint |

### 6.5 MSG91 mapping

| Concern | Design | Source |
|---|---|---|
| Send SMS | `POST https://control.msg91.com/api/v5/flow`, header `authkey`; JSON `{template_id, short_url: "0", recipients: [{mobiles: "91XXXXXXXXXX", <var>: "<value>"}]}`; success response `{type: "success", message: "<request id>"}` ⇒ request id = `provider_message_id`. Treat `type: "error"` as failure even on HTTP 200 (VERIFY) | [MSG91 Send SMS OpenAPI](https://docs.msg91.com/sms/send-sms.openapi.yml) |
| DLT mapping | MSG91 template ↔ DLT template id + approved sender id, configured in the MSG91 panel; MSG91 variables `##name##`, DLT `{#var#}` | [MSG91 help](https://msg91.com/help/dlt-registration-in-india/map-approved-dlt-template-id-with-respective-flow-id-on-msg91-panel) |
| OTP | Recommended: the same Flow API with an OTP DLT template, so the code travels in the JSON body. The SendOTP v5 API (`POST /api/v5/otp`) takes parameters, including an optional `otp`, as URL query parameters — avoid putting codes in URLs. Never use MSG91's verify endpoint (ADR-011 verifies server-side). VERIFY whether Flow-sent OTP templates get OTP-route priority. | [MSG91 OTP template help](https://msg91.com/help/sendotp/where-to-find-the-sendotp-api-how-to-get-template-id) |
| Delivery reports | Dashboard "Webhook (New)" → SMS → "On Report Received": JSON, one payload per recipient, final statuses only (no pending). Status `0` sent, `1` delivered, `2` failed, `9` NDNC (promotional), `16`/`25` rejected | [MSG91 SMS DLR webhook](https://msg91.com/help/webhook-new/how-to-receive-sms-delivery-reports-via-webhook-new) |
| Webhook authentication | No request signature found in MSG91 docs — VERIFY. Mitigation: unguessable secret path segment, IP allowlist if MSG91 publishes source IPs, strict schema validation, request id must exist in our deliveries | — |
| Correlation | Request id from the send response; VERIFY a client-reference field for Flow sends (the OTP webhook documents `CRQID`) | [MSG91 OTP DLR webhook](https://msg91.com/help/webhook-new/how-to-receive-otp-delivery-reports-via-webhook) |
| Error codes | VERIFY MSG91 error list (invalid number, insufficient balance, template not approved, DLT mismatch) and map to §4.2 | — |

### 6.6 Exotel mapping

| Concern | Design | Source |
|---|---|---|
| Call | `POST https://{EXOTEL_SUBDOMAIN}/v1/Accounts/{sid}/Calls/connect`, HTTP Basic `api_key:api_token`; form fields `From` (mechanic number), `CallerId` (ExoPhone), `Url = http://my.exotel.com/{sid}/exoml/start_voice/{app_id}`, `CallType=trans`, `TimeLimit`, `TimeOut`, `StatusCallback`, `StatusCallbackEvents[]=terminal` (+`answered`), `StatusCallbackContentType=application/json`, `CustomField` | [Connect number to call flow](https://developer.exotel.com/docs/voice-v1/api-reference/connect-to-flow) |
| Response | `Call.Sid` ⇒ `provider_message_id`. 200 means accepted, not connected | [Outgoing call to flow](https://developer.exotel.com/docs/voice-v1/api-reference/outgoing-call-to-flow) |
| Data centre | `api.exotel.com` (Singapore) or `api.in.exotel.com` (Mumbai) — prefer Mumbai; VERIFY the account's DC | [Voice v1 overview](https://developer.exotel.com/docs/voice-v1/overview) |
| Rate limit | 20 calls/min ⇒ HTTP 429 ⇒ `RATE_LIMITED`; `notify_voice` queue throttled below it | Voice v1 overview |
| Status callback | Always: `CallSid`, `Status` (`completed`, `failed`, `busy`, `no-answer`), `DateUpdated`, `RecordingUrl`. Event-specific fields (`EventType`, `Legs`, `CustomField`, …) require both `From` and `To` in the original request — flow calls have no `To`, so correlation must not rely on `CustomField` ⇒ signed callback URL `?d={delivery_id}&sig={hmac}` (VERIFY query strings are preserved) | [StatusCallback](https://developer.exotel.com/docs/voice-v1/api-reference/status-callback) |
| Status mapping | `completed` ⇒ `DELIVERED`; `busy`/`no-answer` ⇒ `FAILED` `RECIPIENT_UNREACHABLE` (redial policy §5.6); `failed` ⇒ `FAILED` `RECIPIENT_UNREACHABLE`, no redial | StatusCallback |
| Missing callbacks | Docs warn callbacks may be delayed or fail ⇒ reconcile via the Call Details API by `CallSid` (VERIFY endpoint path) | StatusCallback |
| Callback authentication | VERIFY whether Exotel signs callbacks. Mitigation: per-call HMAC token in the URL, `CallSid` must match the delivery, HTTPS only | — |
| Answering-machine detection | Available (`MachineDetection`, async) — off in MVP | Connect to flow |
| TTS content | Static text per flow configured in Exotel (no variables, no PII) | — |
| Masked calling (S3) | Exotel two-number connect with ExoPhone as caller id — decision + VERIFY | — |

### 6.7 Sandbox adapters (dev/test only)

Sandbox adapters implement the same interfaces, write `sandbox_outbox`, and emit simulated webhooks through
`/v1/webhooks/sandbox/*` so the real parser → status → fallback path is exercised. Reserved test numbers (refused in
production, which also refuses sandbox adapters per ADR-012):

| Number suffix | Scripted outcome |
|---|---|
| `…0001` | WhatsApp synchronous `131026` (recipient unreachable) |
| `…0002` | WhatsApp accepted, never delivered (fallback timer path) |
| `…0003` | WhatsApp accepted, then `failed` webhook |
| `…0004` | SMS provider HTTP 5xx on every attempt (retry + circuit path) |
| `…0005` | SMS accepted, then failed DLR |
| `…0006` | Voice `no-answer` |
| `…0007` | Ambiguous timeout, then a matching webhook arrives |
| any other | `sent` → `delivered` → `read` webhooks |

### 6.8 Configuration (names for `.env.example`, owned by A0)

`NOTIFY_WA_PROVIDER=meta|sandbox`, `WA_GRAPH_API_VERSION`, `WA_WABA_ID`, `WA_PHONE_NUMBER_ID`, `WA_ACCESS_TOKEN`*,
`WA_APP_SECRET`*, `WA_VERIFY_TOKEN`* · `NOTIFY_SMS_PROVIDER=msg91|sandbox`, `MSG91_AUTH_KEY`*, `MSG91_SENDER_ID`,
`MSG91_WEBHOOK_PATH_SECRET`*, `SMS_SECONDARY_PROVIDER` (empty = none) · `NOTIFY_VOICE_PROVIDER=exotel|sandbox`,
`EXOTEL_SUBDOMAIN`, `EXOTEL_ACCOUNT_SID`, `EXOTEL_API_KEY`*, `EXOTEL_API_TOKEN`*, `EXOTEL_CALLER_ID`,
`EXOTEL_CALLBACK_SIGNING_KEY`* · `NOTIFY_EMAIL_PROVIDER=smtp|log`, `SMTP_*`* · `NOTIFY_ADDRESS_HASH_PEPPER`* ·
`APP_BASE_URL` (link building). `*` = secret, never in git.

---

## 7. Template catalogue (DRAFT — requires business approval and provider registration)

Conventions:
- WhatsApp template name = `gg_` + key with dots → underscores + `_v{n}` (e.g. `gg_cust_booking_confirmation_v1`),
  lowercase + underscores per Meta naming rules; language `en` (VERIFY the exact code at creation; send must match);
  named parameters; links as a **URL button with a dynamic suffix** rather than in the body; "₹" allowed.
- SMS: brand prefix "GroomyGaadi:", GSM-7 only ("Rs"), text variables `{#var#}`, link variables `{#url#}`
  (pre-tagging, §5.4). **Len** = measured length with realistic sample values and a 31-character link
  (`https://groomygaadi.in/b/7KQ2MX`); the real domain (B1) is pending — keep link paths short, because a longer
  domain pushes the longest templates (C02, S01, S04) past 160 characters.
- Copy is calm and factual; no promotional lines in service templates.

### 7.1 Customer

| Key | WhatsApp body (UTILITY) | Button | SMS (DLT, Service-Implicit) | Len |
|---|---|---|---|---|
| `cust.booking_confirmation` | Booking {{booking_ref}} is confirmed: {{service_name}} for {{vehicle_label}} on {{slot_date}} at {{slot_time}}. Estimated total ₹{{est_total}}. We will share your mechanic's details once assigned. | Manage booking | GroomyGaadi: Booking {#var#} confirmed. {#var#} for {#var#} on {#var#} at {#var#}. Est. Rs {#var#}. Manage: {#url#} | 158 |
| `cust.reminder_day_before` | Reminder: {{service_name}} for {{vehicle_label}} on {{slot_date}} at {{slot_time}}. Booking {{booking_ref}}. | View booking | GroomyGaadi reminder: {#var#} for {#var#} on {#var#} at {#var#}. Booking {#var#}. Details: {#url#} | 142 |
| `cust.reminder_2h` | Your {{service_name}} is today at {{slot_time}}. Please keep the car and keys ready. Booking {{booking_ref}}. | Track | GroomyGaadi: Your {#var#} is today at {#var#}. Please keep the car and keys ready. Booking {#var#}. Track: {#url#} | 150 |
| `cust.reminder_30m` | Your service for booking {{booking_ref}} starts at {{slot_time}}. You can track your mechanic in the app. | Track | GroomyGaadi: Your service for booking {#var#} starts at {#var#}. Track your mechanic: {#url#} | 120 |
| `cust.mechanic_assigned` | {{mechanic_first_name}}, a verified GroomyGaadi mechanic, is assigned to booking {{booking_ref}} on {{slot_date}} at {{slot_time}}. | View mechanic | GroomyGaadi: {#var#}, a verified mechanic, is assigned to booking {#var#} on {#var#} at {#var#}. Details: {#url#} | 142 |
| `cust.mechanic_changed` | Your mechanic for booking {{booking_ref}} has changed. {{mechanic_first_name}}, a verified GroomyGaadi mechanic, will attend at {{slot_time}}. | View mechanic | GroomyGaadi: Your mechanic for booking {#var#} has changed. {#var#}, a verified mechanic, will attend at {#var#}. Details: {#url#} | 156 |
| `cust.mechanic_on_the_way` | {{mechanic_first_name}} has started for your location. ETA: {{eta_text}}. Booking {{booking_ref}}. | Track | GroomyGaadi: {#var#} has started for your location. ETA {#var#}. Booking {#var#}. Track: {#url#} | 120 |
| `cust.mechanic_approaching` | {{mechanic_first_name}} is about {{eta_minutes}} min away. Booking {{booking_ref}}. | Track | GroomyGaadi: {#var#} is about {#var#} min away. Booking {#var#}. Track: {#url#} | 98 |
| `cust.mechanic_arrived` | {{mechanic_first_name}} has arrived for booking {{booking_ref}}. Please meet them at your car. | View booking | GroomyGaadi: {#var#} has arrived for booking {#var#}. Please meet them at your car. Details: {#url#} | 125 |
| `cust.inspection_completed` | Inspection for booking {{booking_ref}} is complete. The report includes photos and the mechanic's observations. | View report | GroomyGaadi: Inspection for booking {#var#} is complete. View the report and photos: {#url#} | 118 |
| `cust.estimate_ready` | The estimate for booking {{booking_ref}} is ready: ₹{{estimate_total}}. You can approve all items, some items, or ask a question. No additional work starts without your approval. | Review estimate | GroomyGaadi: Estimate for booking {#var#} is ready: Rs {#var#}. No extra work starts without your approval. Review: {#url#} | 148 |
| `cust.estimate_revised` | A revised estimate for booking {{booking_ref}} is ready: ₹{{estimate_total}}. Please review the changes. | Review estimate | GroomyGaadi: A revised estimate for booking {#var#} is ready: Rs {#var#}. Please review it: {#url#} | 124 |
| `cust.work_approved` | You approved {{approved_count}} of {{total_count}} items (₹{{approved_total}}) for booking {{booking_ref}}. | View estimate | GroomyGaadi: You approved {#var#} of {#var#} items (Rs {#var#}) for booking {#var#}. Details: {#url#} | 114 |
| `cust.estimate_declined` | You declined the estimate for booking {{booking_ref}}. No additional work will be done. | Next steps | GroomyGaadi: You declined the estimate for booking {#var#}. No additional work will be done. Next steps: {#url#} | 138 |
| `cust.work_started` | Work has started on your {{vehicle_label}}. Expected completion: {{expected_completion_time}}. Booking {{booking_ref}}. | Track | GroomyGaadi: Work has started on your {#var#}. Booking {#var#}. Expected completion {#var#}. Track: {#url#} | 138 |
| `cust.work_completed` | Work on your {{vehicle_label}} is complete. Booking {{booking_ref}}. The summary includes photos and parts replaced. | View summary | GroomyGaadi: Work on your {#var#} is complete. Booking {#var#}. View the summary and photos: {#url#} | 131 |
| `cust.payment_due` | ₹{{amount}} is due for booking {{booking_ref}}. | Pay now | GroomyGaadi: Rs {#var#} is due for booking {#var#}. Pay securely: {#url#} | 98 |
| `cust.payment_received` | Payment of ₹{{amount}} received for booking {{booking_ref}}. Reference: {{payment_ref}}. | View receipt | GroomyGaadi: Payment of Rs {#var#} received for booking {#var#}. Ref {#var#}. Receipt: {#url#} | 128 |
| `cust.payment_failed` | Your payment of ₹{{amount}} for booking {{booking_ref}} did not go through. | Retry payment | GroomyGaadi: Payment of Rs {#var#} for booking {#var#} did not go through. Retry or get help: {#url#} | 126 |
| `cust.invoice_issued` | Invoice {{invoice_number}} for booking {{booking_ref}} (₹{{amount}}) is ready. *(optional DOCUMENT header: invoice PDF)* | View invoice | GroomyGaadi: Invoice {#var#} for booking {#var#} (Rs {#var#}) is ready: {#url#} | 112 |
| `cust.refund_initiated` | A refund of ₹{{amount}} for booking {{booking_ref}} has been initiated. Reference: {{refund_ref}}. It usually reaches your account in {{refund_timeline}}. | View booking | GroomyGaadi: Refund of Rs {#var#} for booking {#var#} is initiated. Ref {#var#}. It usually reaches your account in {#var#}. | 142 |
| `cust.warranty_activated` | Your service warranty for booking {{booking_ref}} is active until {{warranty_end_date}}. Coverage, exclusions and terms are in your account. | View warranty | GroomyGaadi: Service warranty for booking {#var#} is active until {#var#}. Coverage and terms: {#url#} | 132 |
| `cust.feedback_request` | How was your service for booking {{booking_ref}}? Your rating helps us improve. | Rate service | GroomyGaadi: Please rate your service for booking {#var#}. Your feedback helps us improve: {#url#} | 124 |
| `cust.assignment_pending` | We are still confirming a mechanic for booking {{booking_ref}} on {{slot_date}}. We will update you by {{update_by_time}}. You can also reschedule or contact support. | View options | GroomyGaadi: We are still confirming a mechanic for booking {#var#} on {#var#}. We will update you by {#var#}. Options: {#url#} | 157 |
| `cust.mechanic_delayed` | Your mechanic is running late for booking {{booking_ref}}. New ETA: {{new_eta_time}}. We are sorry for the delay. | Track | GroomyGaadi: Your mechanic is running late for booking {#var#}. New ETA {#var#}. Sorry for the delay. Track: {#url#} | 143 |
| `cust.booking_rescheduled` | Booking {{booking_ref}} is rescheduled to {{slot_date}} at {{slot_time}}. | View booking | GroomyGaadi: Booking {#var#} is rescheduled to {#var#} at {#var#}. Details: {#url#} | 113 |
| `cust.booking_cancelled` | Your booking {{booking_ref}} on {{slot_date}} is cancelled. Any refund due will be confirmed in a separate message. | View booking | GroomyGaadi: Your booking {#var#} on {#var#} is cancelled. Any refund due will be confirmed separately. Details: {#url#} | 149 |
| `cust.booking_cancelled_by_us` | We had to cancel booking {{booking_ref}} on {{slot_date}}. We are sorry for the inconvenience. You can rebook or contact support. | Rebook or get help | GroomyGaadi: We had to cancel booking {#var#} on {#var#}. We are sorry. Rebook or get help: {#url#} | 128 |
| `cust.address_updated` | The service location for booking {{booking_ref}} is updated to {{locality}}. | View booking | GroomyGaadi: Service location for booking {#var#} is updated to {#var#}. Details: {#url#} | 116 |
| `cust.warranty_claim_received` | Your warranty claim {{claim_ref}} is received. We will contact you within {{response_sla}}. | View claim | GroomyGaadi: Warranty claim {#var#} is received. We will contact you within {#var#}. Status: {#url#} | 127 |
| `cust.warranty_claim_update` | Warranty claim {{claim_ref}}: {{claim_status}}. | View claim | GroomyGaadi: Warranty claim {#var#} status: {#var#}. Details: {#url#} | 108 |
| `cust.warranty_claim_resolved` | Warranty claim {{claim_ref}} is resolved: {{resolution}}. | View details | GroomyGaadi: Warranty claim {#var#} is resolved: {#var#}. Details: {#url#} | 114 |
| `cust.workshop_transfer_proposed` | Your {{vehicle_label}} needs repair at our workshop. Please review the findings and approve pickup. Booking {{booking_ref}}. | Review | GroomyGaadi: Your {#var#} needs workshop repair. Booking {#var#}. Review the findings and approve pickup: {#url#} | 144 |
| `cust.pickup_scheduled` | Pickup of your {{vehicle_label}} is scheduled for {{pickup_date}} at {{pickup_time}}. Booking {{booking_ref}}. | View booking | GroomyGaadi: Pickup of your {#var#} is scheduled for {#var#} at {#var#}. Booking {#var#}. Details: {#url#} | 141 |
| `cust.vehicle_picked_up` | Your {{vehicle_label}} has been picked up for workshop repair. The handover report records its condition. | View report | GroomyGaadi: Your {#var#} has been picked up for workshop repair. Booking {#var#}. Handover report: {#url#} | 138 |
| `cust.workshop_delay` | Work on your {{vehicle_label}} will take longer than planned. New expected time: {{new_expected_time}}. | View details | GroomyGaadi: Work on your {#var#} will take longer than planned. New expected time {#var#}. Details: {#url#} | 149 |
| `cust.out_for_delivery` | Your {{vehicle_label}} is out for delivery. ETA: {{eta_text}}. Booking {{booking_ref}}. | Track | GroomyGaadi: Your {#var#} is out for delivery. ETA {#var#}. Booking {#var#}. Track: {#url#} | 121 |
| `cust.vehicle_delivered` | Your {{vehicle_label}} has been delivered. Booking {{booking_ref}}. Your service record is updated. | View record | GroomyGaadi: Your {#var#} has been delivered. Booking {#var#}. Service record: {#url#} | 117 |
| `cust.mechanic_waiting` | Your mechanic has arrived for booking {{booking_ref}} and is waiting. Please respond or contact us. | View booking | GroomyGaadi: Your mechanic has arrived for booking {#var#} and is waiting. Please respond or contact us: {#url#} | 138 |
| `cust.support_update` | Update on your request {{ticket_ref}}: {{ticket_status}}. | View request | GroomyGaadi: Update on your request {#var#}: {#var#}. Details: {#url#} | 108 |

Variables such as `claim_status`, `resolution`, `ticket_status` are fixed enum labels from config (DLT-safe), never
free text.

### 7.2 Authentication

| Key | WhatsApp (AUTHENTICATION) | Button | SMS (DLT) | Len |
|---|---|---|---|---|
| `auth.otp` | Meta's preset authentication body with security recommendation and a 5-minute expiry footer; TTL 300 s | Copy code | {#var#} is your GroomyGaadi login code. It expires in 5 minutes. Do not share it with anyone. | 92 |

Optional: an origin-bound last line for WebOTP autofill (`@{domain} #{code}`) once B1 is fixed — VERIFY DLT
acceptance.

### 7.3 Mechanic

| Key | WhatsApp body (UTILITY) | Button | SMS (DLT, Service-Implicit) | Len |
|---|---|---|---|---|
| `mech.job_offered` | New job {{booking_ref}}: {{service_name}} on {{slot_date}} at {{slot_time}}, {{locality}}. Please accept or decline by {{accept_by_time}}. | Open job | GroomyGaadi: New job {#var#}: {#var#}, {#var#} {#var#}, {#var#}. Accept by {#var#} in the app: {#url#} | 143 |
| `mech.job_confirmed` | Job {{booking_ref}} is confirmed for {{slot_date}} at {{slot_time}}. Customer address and contact are available in the app. | Open job | GroomyGaadi: Job {#var#} confirmed for {#var#} at {#var#}. Customer address and contact are in the app: {#url#} | 141 |
| `mech.accept_reminder` | Job {{booking_ref}} ({{slot_date}} {{slot_time}}, {{locality}}) is awaiting your response. Please respond by {{accept_by_time}}. | Open job | GroomyGaadi: Job {#var#} ({#var#} {#var#}, {#var#}) is awaiting your response. Accept by {#var#}: {#url#} | 137 |
| `mech.upcoming_job` | Upcoming job {{booking_ref}} at {{slot_time}} in {{locality}}. Start your journey from the app when you leave. | Open job | GroomyGaadi: Upcoming job {#var#} at {#var#} in {#var#}. Start your journey from the app: {#url#} | 125 |
| `mech.job_rescheduled` | Job {{booking_ref}} has moved from {{old_slot}} to {{new_slot}}. | Open job | GroomyGaadi: Job {#var#} moved from {#var#} to {#var#}. Check the app: {#url#} | 128 |
| `mech.job_cancelled` | Job {{booking_ref}} on {{slot_date}} at {{slot_time}} is cancelled. Please do not travel. | View jobs | GroomyGaadi: Job {#var#} on {#var#} at {#var#} is cancelled. Do not travel. Details: {#url#} | 122 |
| `mech.job_unassigned` | You are no longer assigned to job {{booking_ref}} on {{slot_date}}. Please do not travel. | View jobs | GroomyGaadi: You are no longer assigned to job {#var#} on {#var#}. Do not travel. Details: {#url#} | 127 |
| `mech.job_location_changed` | The location for job {{booking_ref}} has changed to {{locality}}. Check the new address in the app before travelling. | Open job | GroomyGaadi: Location for job {#var#} has changed to {#var#}. See the new address in the app: {#url#} | 128 |
| `mech.work_approved` | The customer approved {{approved_count}} of {{total_count}} items for job {{booking_ref}}. Do only the approved items. | Open job | GroomyGaadi: Customer approved {#var#} of {#var#} items for job {#var#}. Do only the approved items: {#url#} | 122 |
| `mech.estimate_declined` | The customer declined the estimate for job {{booking_ref}}. Do not start additional work. | Open job | GroomyGaadi: Customer declined the estimate for job {#var#}. Do not start additional work. Next steps: {#url#} | 136 |
| `mech.completion_reminder` | Job {{booking_ref}} is past its expected finish time. Submit completion with evidence, or update the status. | Open job | GroomyGaadi: Job {#var#} is past its expected finish time. Submit completion with evidence or update status: {#url#} | 142 |

### 7.4 Ops, in-app-only, email and voice

| Key | Channel | Draft |
|---|---|---|
| `ops.alert` | WA (UTILITY) / SMS (DLT) | WA: "Ops alert: {{alert_label}} for booking {{booking_ref}}." + button "Open console". SMS: "GroomyGaadi ops: {#var#} for booking {#var#}. Open console: {#url#}" (len 108) |
| `cust.booking_receipt` | APP + EMAIL | Title "Booking confirmed" · body "{service_name} for {vehicle_label}, {slot_date} at {slot_time}. Estimated total ₹{price_total}." · email subject "Booking {booking_ref} confirmed — GroomyGaadi" |
| `cust.workshop_stage` | APP | Title "{stage_label}" · body "Booking {booking_ref}. See the timeline for details." |
| `mech.offer_expired` | APP | "The offer for job {booking_ref} has expired." |
| Email variants | EMAIL | Subjects for `cust.payment_received`, `cust.invoice_issued` (PDF attached), `cust.refund_initiated`, `cust.booking_cancelled(_by_us)`, `cust.booking_rescheduled`, `cust.estimate_ready`, `cust.warranty_activated`, `cust.warranty_claim_resolved`, `cust.support_update` reuse the WhatsApp copy |
| `voice.mech_new_job` | VOICE (static TTS) | "Hello, this is GroomyGaadi. You have a new job request. Please open the GroomyGaadi mechanic app to accept or decline. Thank you." |
| `voice.mech_urgent_change` | VOICE (static TTS) | "Hello, this is GroomyGaadi. One of your jobs today has been changed or cancelled. Please open the GroomyGaadi mechanic app before you travel. Thank you." |
| `voice.mech_upcoming_job` | VOICE (static TTS, off by default) | "Hello, this is GroomyGaadi. Your next job starts soon. Please open the mechanic app and start your journey when you leave. Thank you." |

**Registration count (MVP):** 53 WhatsApp templates (40 customer + 1 authentication + 11 mechanic + 1 ops),
53 DLT SMS templates (same keys; some with SMS fallback off by default), 3 Exotel flows.

**Localisation (future):** Kannada and Hindi as separate template rows per locale (separate WhatsApp language
entries; DLT Unicode templates registered separately; 70 characters per segment). `users.preferred_locale` selects
the row; English is the fallback.

---

## 8. Data model requirements (for A3 to reconcile into DOMAIN_MODEL.md)

Conventions follow ADR-004: UUIDv7 ids, `timestamptz` (UTC), `version int` on mutable aggregates, guarded updates.
Enums shown as `CHECK` lists (A3 may choose Postgres enums).

### 8.1 `notifications` (logical message)

| Column | Type / constraint |
|---|---|
| id | uuid PK |
| template_key | text NOT NULL |
| audience | text NOT NULL CHECK IN ('CUSTOMER','MECHANIC','STAFF') |
| recipient_user_id | uuid NULL FK users(id) — NULL only for phone-only subjects (not used in MVP) |
| booking_id | uuid NULL FK bookings(id) |
| aggregate_type, aggregate_id | text NOT NULL, uuid NOT NULL |
| source_event_id | uuid NULL FK domain_events(id) |
| scheduled_reminder_id | uuid NULL FK scheduled_reminders(id) |
| resent_from_id | uuid NULL FK notifications(id) |
| priority | text NOT NULL CHECK IN ('URGENT','STANDARD','LOW') |
| is_critical | boolean NOT NULL DEFAULT false |
| locale | text NOT NULL DEFAULT 'en' |
| variables | jsonb NOT NULL DEFAULT '{}' — render inputs; never secrets or OTP; redacted after retention |
| dedupe_key | text NOT NULL **UNIQUE** |
| status | text NOT NULL CHECK IN ('PENDING','IN_PROGRESS','DELIVERED','FAILED','CANCELLED','SKIPPED','EXPIRED') |
| status_reason | text NULL (e.g. SUPERSEDED, NO_CHANNEL, CONSENT_MISSING) |
| not_before, expires_at | timestamptz NULL |
| escalated_at | timestamptz NULL; escalation_level text NULL CHECK IN ('P1','P2','P3') |
| resolved_at, resolved_by, resolution_note | timestamptz NULL, uuid NULL FK users, text NULL |
| created_at, updated_at, version | standard |

Indexes: `(booking_id, created_at)`; `(recipient_user_id, created_at DESC)` (inbox); partial `(created_at) WHERE
status IN ('FAILED','EXPIRED') AND resolved_at IS NULL` (failures inbox).

### 8.2 `notification_deliveries` (per channel/provider)

| Column | Type / constraint |
|---|---|
| id | uuid PK (also the provider correlation id) |
| notification_id | uuid NOT NULL FK notifications(id) |
| channel | text NOT NULL CHECK IN ('IN_APP','WHATSAPP','SMS','VOICE','EMAIL') |
| provider | text NOT NULL ('inapp','meta_wa','msg91','sms_secondary','exotel','smtp','sandbox') |
| step | smallint NOT NULL (position in chain) |
| fallback_of_id | uuid NULL FK notification_deliveries(id) |
| manual_retry_no | smallint NOT NULL DEFAULT 0 |
| template_id | uuid NOT NULL FK notification_templates(id) (exact version used) |
| to_address | text NOT NULL — E.164 / email / user id; masked after retention |
| to_address_hash | bytea NOT NULL — HMAC-SHA256(pepper, normalised address) |
| status | text NOT NULL CHECK IN ('PENDING','SENDING','ACCEPTED','SENT','DELIVERED','READ','FAILED','EXPIRED','SKIPPED','CANCELLED','DEAD') |
| status_reason | text NULL |
| provider_message_id | text NULL |
| provider_recipient_id | text NULL (WhatsApp BSUID) |
| is_sandbox | boolean NOT NULL DEFAULT false |
| attempt_count | int NOT NULL DEFAULT 0 |
| last_error_class, last_error_code, last_error_detail | text NULL (sanitised) |
| river_job_id | bigint NULL |
| queued_at, sending_at, ambiguous_at, accepted_at, sent_at, delivered_at, read_at, failed_at, terminal_at | timestamptz NULL |
| fallback_due_at | timestamptz NULL |
| rendered_preview | text NULL — body as sent (OTP masked) |
| pricing_category | text NULL; sms_segments smallint NULL |
| created_at, updated_at | standard |

Constraints: **`UNIQUE (notification_id, channel, provider, manual_retry_no)`**; `UNIQUE (provider,
provider_message_id) WHERE provider_message_id IS NOT NULL`; `CHECK (channel = 'IN_APP' OR status NOT IN
('ACCEPTED','SENT','DELIVERED','READ') OR provider_message_id IS NOT NULL)`. Indexes: `(status, fallback_due_at)`
partial for pending fallbacks; `(to_address_hash, channel, created_at DESC)` for the recent-unreachable check.
Status transitions are monotonic and enforced in application code (rank-guarded `UPDATE`).

### 8.3 `notification_templates`

| Column | Type / constraint |
|---|---|
| id | uuid PK |
| template_key, channel, locale, provider | text NOT NULL |
| version | int NOT NULL |
| is_active | boolean NOT NULL DEFAULT false |
| title, subject | text NULL (in-app title, email subject) |
| body | text NOT NULL (canonical copy with named placeholders) |
| variables | jsonb NOT NULL — `[{name, type: text/url/amount/date/time, max_len, pii, example}]` |
| provider_template_name, provider_template_id, provider_language | text NULL |
| wa_category | text NULL CHECK IN ('UTILITY','AUTHENTICATION','MARKETING') |
| wa_ttl_seconds | int NULL |
| dlt_template_id, dlt_header | text NULL |
| dlt_category | text NULL CHECK IN ('SERVICE_IMPLICIT','SERVICE_EXPLICIT','TRANSACTIONAL','PROMOTIONAL') |
| voice_flow_id | text NULL |
| provider_status | text NOT NULL CHECK IN ('DRAFT','SUBMITTED','APPROVED','REJECTED','PAUSED','DISABLED','ARCHIVED') |
| provider_status_at | timestamptz NULL |
| is_draft_business_data | boolean NOT NULL DEFAULT true (ADR-014) |
| approved_by, approved_at | uuid NULL, timestamptz NULL (business approval) |
| created_at, updated_at | standard |

Constraints: `UNIQUE (template_key, channel, locale, provider, version)`; partial `UNIQUE (template_key, channel,
locale, provider) WHERE is_active`. Production startup check (with ADR-012's sandbox refusal): every active SMS
template has `dlt_template_id`, every active WhatsApp template is `APPROVED`, none is `is_draft_business_data`.

### 8.4 `scheduled_reminders`

| Column | Type / constraint |
|---|---|
| id | uuid PK |
| kind | text NOT NULL CHECK IN ('CUSTOMER_T24H','CUSTOMER_T2H','CUSTOMER_T30M','CUSTOMER_FEEDBACK','MECHANIC_ACCEPT','MECHANIC_UPCOMING','MECHANIC_COMPLETION','OPS_JOB_OVERRUN') |
| booking_id | uuid NOT NULL FK bookings(id) |
| assignment_id | uuid NULL FK assignments(id) (mechanic/ops kinds) |
| recipient_user_id | uuid NULL FK users(id) (NULL for ops roster) |
| anchor_at | timestamptz NOT NULL |
| offset_minutes | int NOT NULL |
| fire_at | timestamptz NOT NULL |
| schedule_version | int NOT NULL (booking.schedule_version at creation) |
| policy_id | uuid NOT NULL FK reminder_policies(id) |
| status | text NOT NULL CHECK IN ('PENDING','FIRED','CANCELLED','SKIPPED','FAILED') |
| status_reason | text NULL (RESCHEDULED, BOOKING_CANCELLED, ADDRESS_CHANGED, ASSIGNMENT_ENDED, LEAD_TIME_TOO_SHORT, VERSION_MISMATCH, STATE_NOT_ELIGIBLE, STALE, NO_CHANNEL, CONSENT_MISSING) |
| river_job_id | bigint NULL |
| notification_id | uuid NULL FK notifications(id) (set when FIRED) |
| fired_at, cancelled_at | timestamptz NULL |
| created_at, updated_at | standard |

Constraints: partial **`UNIQUE (booking_id, kind, COALESCE(recipient_user_id, '00000000-0000-0000-0000-000000000000'))
WHERE status = 'PENDING'`** (expression index); `CHECK (status <> 'FIRED' OR notification_id IS NOT NULL)`. Index
`(status, fire_at)`.

### 8.5 `reminder_policies` (settings, ADR-014)

`id` uuid PK · `kind` text UNIQUE · `enabled` boolean · `offset_minutes` int · `anchor` text ·
`min_gap_after_confirmation_minutes` int · `max_lateness_minutes` int · `priority` text · `voice_enabled` boolean ·
`is_draft_business_data` boolean · `updated_by`, `updated_at`, `version`. Changes audited; changes apply to reminders
created afterwards (existing rows keep their `fire_at`).

### 8.6 `communication_consents` (append-only)

| Column | Type / constraint |
|---|---|
| id | uuid PK |
| user_id | uuid NULL FK users(id) |
| phone_e164 | text NULL (subjects without an account, e.g. launch waitlist) |
| channel | text NOT NULL CHECK IN ('WHATSAPP','SMS','VOICE','EMAIL') |
| purpose | text NOT NULL CHECK IN ('SERVICE_UPDATES','PROMOTIONAL','LAUNCH_ALERTS') |
| status | text NOT NULL CHECK IN ('GRANTED','WITHDRAWN') |
| basis | text NOT NULL CHECK IN ('EXPLICIT_CONSENT','SERVICE_RELATIONSHIP','CONTRACT') — VERIFY naming with counsel |
| source | text NOT NULL CHECK IN ('WEB_LOGIN','WEB_BOOKING','WEB_SETTINGS','MECHANIC_APP_SETTINGS','STAFF_ONBOARDING','WHATSAPP_KEYWORD','WA_USER_PREFERENCES','PROVIDER_ERROR','SUPPORT_AGENT','SYSTEM') |
| consent_text_version | text NULL — required when basis = EXPLICIT_CONSENT |
| captured_at | timestamptz NOT NULL |
| ip | inet NULL; user_agent text NULL; session_id uuid NULL |
| recorded_by | uuid NULL FK users(id) (staff-recorded) |
| evidence_ref | text NULL (webhook event id, ticket id) |
| created_at | timestamptz NOT NULL |

Constraints: `CHECK (user_id IS NOT NULL OR phone_e164 IS NOT NULL)`; `CHECK (basis <> 'EXPLICIT_CONSENT' OR
consent_text_version IS NOT NULL)`; no UPDATE/DELETE grants for the app role (retention job excepted). Index
`(user_id, channel, purpose, captured_at DESC)`. View `communication_consent_current` (latest row per subject,
channel, purpose).

### 8.7 `provider_webhook_events`

| Column | Type / constraint |
|---|---|
| id | uuid PK |
| provider, endpoint | text NOT NULL |
| dedupe_key | text NOT NULL (hex SHA-256 of raw body) |
| signature_valid | boolean NOT NULL |
| headers | jsonb NOT NULL (allowlisted: signature, content-type, user-agent) |
| body | jsonb NULL — NULL when the signature is invalid |
| received_at | timestamptz NOT NULL |
| processing_status | text NOT NULL CHECK IN ('RECEIVED','PROCESSED','PARTIALLY_MATCHED','IGNORED','FAILED') |
| processed_at, processing_error | timestamptz NULL, text NULL |
| river_job_id | bigint NULL |

Constraint: `UNIQUE (provider, dedupe_key) WHERE signature_valid`. Retention 90 days.

### 8.8 Supporting tables

| Table | Columns | Purpose |
|---|---|---|
| `notification_event_receipts` | event_id uuid PK FK domain_events, processed_at, notifications_created int, outcome text | Sweeper / replay bookkeeping (§1.4) |
| `provider_health` | provider text PK, channel text, state text CHECK IN ('CLOSED','OPEN','HALF_OPEN'), since timestamptz, reason text, window_attempts int, window_failures int, updated_at | Circuit breaker (§4.5) |
| `inbound_messages` | id uuid PK, provider, provider_message_id text UNIQUE, from_phone_e164 NULL, provider_user_id NULL, user_id NULL FK, text, received_at, handled_as CHECK IN ('STOP','START','AUTO_REPLIED','FORWARDED_TO_SUPPORT','IGNORED'), webhook_event_id FK | STOP/START evidence, support follow-up (90-day retention) |
| `sandbox_outbox` (ADR-012) | id, channel, provider_slot, delivery_id FK, to_address, payload jsonb, scripted_outcome, created_at | Non-prod record of "sent" messages |

### 8.9 Requests on A3-owned tables and settings

- **PROPOSED** `bookings.schedule_version int NOT NULL DEFAULT 1` — incremented only on slot or location change (§3.3).
- `users.preferred_locale text NOT NULL DEFAULT 'en'`; `users.email_verified_at timestamptz NULL`.
- Settings (A3's settings table, or a `notification_settings` row with version + audit): quiet hours, fallback
  windows, per-booking volume cap, voice limits and kill switch, ops on-call roster (users + phones), support URL,
  refund-timeline and claim-SLA labels.
- Event payload fields in §2.7; new events in §2.7.
- `audit_log` entries for every ops notification action, template/policy change and staff-recorded consent.

---

## 9. Test plan

Runs per ADR-016: Go unit tests; integration tests against real Postgres + River with sandbox adapters and a
controllable clock; A7 Playwright E2E against real API + sandbox adapters.

### 9.1 Unit

| ID | Area | Cases |
|---|---|---|
| NT-U-01 | Rule coverage | Golden table: every §6 customer (18) and mechanic (11) message maps to a rule; a test fails if a message has no rule or a rule references an unknown template key. |
| NT-U-02 | Routing | Each matrix row: event + read model ⇒ expected recipients, chain, priority, dedupe key. Includes `estimate.sent` rev > 1 and `estimate.revised` producing the same key. |
| NT-U-03 | Masking | Property test: mechanic variable builders never output address, phone, customer name or registration number for any assignment state; pre-acceptance problem text has phone/email redacted. |
| NT-U-04 | Consent | WA without opt-in ⇒ chain starts at SMS; withdrawn channel never used; critical customer messages still go by SMS. |
| NT-U-05 | Quiet hours | IST boundaries (20:59 vs 21:00, 07:59 vs 08:00, across midnight); URGENT ignores; LOW window 10–20; voice hours. |
| NT-U-06 | Reminder maths | §3.5 table rows; slot at 08:00 IST ⇒ T−24h at 02:30 UTC the day before; STANDARD reminder moved earlier, never later, when configured into quiet hours. |
| NT-U-07 | Rendering | Variable count/order matches WA template; every SMS ≤ 160 GSM-7 characters with each variable at `max_len`; no non-GSM characters (₹) in SMS; per-variable length enforced. |
| NT-U-08 | Error mapping | Provider code ⇒ class table (e.g. 131026 ⇒ RECIPIENT_UNREACHABLE, 130429 ⇒ RATE_LIMITED, 132001 ⇒ TEMPLATE_INVALID, 131042 ⇒ PROVIDER_ACCOUNT, Exotel 429 ⇒ RATE_LIMITED, MSG91 16/25 ⇒ TEMPLATE_INVALID). |
| NT-U-09 | Webhook auth | Meta: valid signature; tampered body; missing/garbled header; GET handshake with wrong token ⇒ 403, right token ⇒ challenge echoed. Exotel: bad HMAC ⇒ 401. MSG91: wrong path secret ⇒ 404. |
| NT-U-10 | Status monotonicity | `read` before `delivered`; duplicate `delivered`; `failed` after `delivered` ignored; terminal never regresses. |
| NT-U-11 | Circuit breaker | Thresholds open/half-open/close; recipient-level failures do not count. |
| NT-U-12 | Voice limits | Per-assignment, per-day, min-gap and redial caps; no redial after in-app open / WA read. |

### 9.2 Integration (Postgres + River, sandbox adapters, fake clock)

| ID | Case | Expected |
|---|---|---|
| NT-I-01 | Outbox atomicity | Booking confirm tx rolled back ⇒ no domain event, no job, no notification. Committed ⇒ exactly one C01 + one C02 per recipient. |
| NT-I-02 | Dispatch idempotency | Run `notify.dispatch` twice / replay the event ⇒ no extra notifications. |
| NT-I-03 | Sweeper | Delete the dispatch job after commit ⇒ sweeper re-enqueues within 5 min ⇒ notification created once. |
| NT-I-04 | Crash after provider accept | Kill the worker between adapter success and `ACCEPTED` commit ⇒ reconcile adopts the matching webhook; no second send. |
| NT-I-05 | Ambiguous timeout | Number `…0007` ⇒ no blind resend; matching webhook adopted. Voice ambiguity ⇒ no redial. |
| NT-I-06 | Duplicate webhooks | Same Meta payload POSTed 3 times ⇒ one `provider_webhook_events` row, one status transition. |
| NT-I-07 | Late booking | Booking 40 min ahead ⇒ T−24h and T−2h `SKIPPED (LEAD_TIME_TOO_SHORT)`, T−30m `PENDING`. |
| NT-I-08 | Consent STOP/START | Inbound "STOP" ⇒ WA consent withdrawn, one confirmation sent, next notification uses SMS; "START" restores WA. |
| NT-I-09 | Quiet-hours deferral | `cust.feedback_request` due 22:00 ⇒ snoozed to 10:00; APP delivered immediately. |
| NT-I-10 | Superseded | `cust.mechanic_on_the_way` queued while stage moves to `MECHANIC_ARRIVED` ⇒ delivery `CANCELLED (SUPERSEDED)`. |
| NT-I-11 | Ops actions | Retry, resend, resolve, cancel, bulk retry (dry-run then execute) — audited, idempotent with the same key. |
| NT-I-12 | Template paused webhook | `message_template_status_update` to PAUSED ⇒ binding unhealthy, O09 raised, new sends go to SMS. |

### 9.3 Brief tests and scenarios

**TEST 7 — reschedule replaces reminders**
- Given a booking 3 days ahead with an ACCEPTED assignment ⇒ 3 customer reminders + `MECHANIC_UPCOMING`,
  `MECHANIC_COMPLETION`, `OPS_JOB_OVERRUN` are `PENDING` with `schedule_version = 1`.
- When the customer reschedules to a slot 4 days ahead (assignment kept).
- Then, in the same transaction: all old rows `CANCELLED (RESCHEDULED)`, their River jobs cancelled; new rows
  `PENDING` with new `fire_at` and `schedule_version = 2`; one `cust.booking_rescheduled` and one
  `mech.job_rescheduled`.
- Advance the clock through both the old and new fire times ⇒ only new reminders fire; force-executing an old job
  (simulated race) ⇒ no-op; exactly one delivery chain per reminder kind.
- Variant: reschedule releases the assignment ⇒ mechanic gets `mech.job_unassigned`; mechanic reminders cancelled,
  not recreated.

**TEST 8 — cancel notifies mechanic and cancels reminders**
- Given a booking with an ACCEPTED assignment and pending customer + mechanic reminders.
- When the customer cancels.
- Then: `cust.booking_cancelled` (APP + WA → SMS); `mech.job_cancelled` (APP + WA → SMS; VOICE `voice.mech_urgent_change`
  only if the job starts within 4 h, voice is enabled and it is within voice hours); all reminders
  `CANCELLED (BOOKING_CANCELLED)`; no reminder notification is ever created afterwards. (Slot release is A3's
  assertion in the same test.)
- Variant: ops cancels ⇒ `cust.booking_cancelled_by_us`; mechanic delivery fails on every channel (`…0001`, `…0005`,
  `…0006`) ⇒ `notification.escalated` ⇒ O07 P1.

**Scenario 18 — WhatsApp fails**
- (a) Synchronous `131026` (`…0001`) ⇒ SMS sent immediately; notification `DELIVERED` via SMS; later notifications
  to that number start at SMS for 7 days.
- (b) `failed` webhook (`…0003`) ⇒ SMS immediately.
- (c) No status (`…0002`) ⇒ `fallback_check` at 3 min (URGENT) / 10 min (STANDARD) ⇒ SMS.
- (d) WhatsApp `delivered` arrives after the SMS was sent ⇒ no third message; notification counted delivered once.
- (e) Template paused ⇒ SMS + O09.
- In all cases no ops alert unless every channel fails.

**Scenario 19 — SMS provider down**
- Primary returns 5xx (`…0004`) ⇒ retries per policy ⇒ circuit `OPEN` after threshold ⇒ one O08 P1 (deduped) ⇒
  secondary SMS slot used when configured.
- No secondary ⇒ SMS deliveries `FAILED`; APP delivered; customers with WA opt-in still get WA; critical mechanic
  message ⇒ VOICE (if enabled) + O07.
- Recovery: `HALF_OPEN` probes succeed ⇒ `CLOSED`; bulk retry of failed non-expired items from the outage window.

**Scenario 20 — reminder fires after cancellation**
- Cancel at slot − 31 min while the T−30m job is about to run; force River to execute it anyway (bypassing the
  cancellation) ⇒ reminder stays `CANCELLED`, zero notifications and deliveries.
- Variant: job already `running` when cancellation commits ⇒ worker sees `CANCELLED` under `FOR UPDATE` ⇒ no-op.
- Variant: stale `schedule_version` (reschedule raced the fire) ⇒ `SKIPPED (VERSION_MISMATCH)`.

### 9.4 E2E (A7, Playwright, sandbox adapters)

- T1: confirmation visible in-app; C02 present in the sandbox outbox labelled "SANDBOX — not delivered".
- T2: admin assigns ⇒ M01 in sandbox outbox and mechanic in-app; accept ⇒ C06 to customer.
- T7 and T8 as in §9.3 through the UI.
- Mechanic app never displays customer address/phone before acceptance; external sandbox messages to mechanics
  contain none (A7 security check).

### 9.5 Provider verification (RELEASE_CHECKLIST, real credentials)

Every WhatsApp template approved and sent to a test phone; status webhooks received and signature-verified; every
DLT template delivered via MSG91 (content-match scrubbing passes); DLR webhook received; OTP delivered; Exotel call
to a test mechanic phone with status callback received; STOP/START tested on a real number.

---

## 10. Decisions required and VERIFY register

### 10.1 Business / provider decisions

| # | Decision | Draft default in this design |
|---|---|---|
| N1 | WhatsApp: Meta Business verification, WABA, dedicated phone number (not used on the WhatsApp app), display name "GroomyGaadi"; direct Cloud API vs a BSP | Direct Cloud API |
| N2 | MSG91 + DLT: PE registration (legal entity), service header(s), registration of 53 SMS templates, URL whitelisting of the production domain (needs B1) | Header placeholder; templates DRAFT |
| N3 | Secondary SMS provider (yes/no, which) | None — slot designed, not wired |
| N4 | Exotel: account DC (Mumbai preferred), ExoPhone / 1600-series compliance, 3 static TTS flows, masked calling | Voice for mechanics only; masked calling decided in S3 |
| N5 | Consent texts (customer WhatsApp, promotional, mechanic onboarding) — legal review (B11) | Drafts in §5.2 |
| N6 | Confirm customer address/phone never appear in mechanic WhatsApp/SMS (in-app only) | In-app only |
| N7 | Confirm no automated voice calls to customers in MVP | Off |
| N8 | Quiet hours, voice hours, voice limits, per-booking volume cap | §5.5, §5.6, §1.2 |
| N9 | Reminder offsets and `min_gap_after_confirmation` refinement | T−24h / T−2h / T−30m; gaps 2 h / 30 min / 5 min |
| N10 | Feedback request timing and channel (risk of MARKETING re-categorisation) | +2 h, APP + WA, no SMS |
| N11 | Links in messages: login required, or short-lived signed read-only tracking links | Login required (signed links need A7 review) |
| N12 | Inbound WhatsApp handling: auto-reply text, support contact | One auto-reply per 24 h |
| N13 | Retention periods | §5.7 |
| N14 | Email provider and sender domain (SPF/DKIM/DMARC) | Optional; `log` adapter until decided |
| N15 | Ops on-call roster and P1 escalation numbers; P2 acknowledgement SLA | To be configured in ops |
| N16 | Text values used in templates: refund timeline, warranty-claim response SLA | Config labels, DRAFT |
| N17 | Web Push for the mechanic PWA | Future |
| N18 | Approval of all template copy in §7 | DRAFT |

### 10.2 VERIFY register

| Item | Check against |
|---|---|
| DLT category for OTP from a non-bank entity (Service-Implicit vs Transactional) | Operator DLT portal / MSG91 onboarding |
| Service header format and 2025 header-type identification | TCCCPR (Second Amendment) Regulations 2025; DLT portal |
| Variable pre-tag vocabulary (`#url#` etc.) and per-variable length cap | TRAI direction of 18 Nov 2025; operator DLT portal |
| Opt-out requirement/text in service SMS after the 2025 amendment | TCCCPR 2018 as amended (trai.gov.in regulations) |
| 1600-series applicability to automated mechanic calls and masked calls; Exotel caller-id provisioning | TCCCPR 2025 amendment; Exotel |
| Whether a DLT template/header can be used through a second aggregator (secondary SMS slot) | DLT portal; secondary provider |
| Promotional time window and DND scope (future marketing) | TCCCPR 2018 as amended |
| Meta send response shape (`messages[0].id`), language code to use, current Graph API version | Meta Cloud API Messages reference |
| Feedback-survey template categorisation | Meta template categorisation guidelines |
| WhatsApp pricing for India (utility inside service window billable from 1 Oct 2026) | Meta pricing page |
| MSG91: `type:"error"` with HTTP 200, error code list, client reference in Flow API, DLR webhook authentication, report API for reconciliation, OTP route priority for Flow-sent OTP | docs.msg91.com / MSG91 support |
| Exotel: callback signing, query-string preservation in `StatusCallback`, Call Details API path, account DC | developer.exotel.com |
| Provider request idempotency keys (none assumed) | Meta, MSG91, Exotel docs |
| SMS DLR TTL / pending behaviour | MSG91 / operators |
| Consent `basis` naming and retention of consent evidence; cross-border processing via Meta; DPDP Rules 2025 obligations and dates | Counsel; DPDP Act 2023; DPDP Rules 2025 |
| Refund event timing (created vs processed) and duplicate-capture flag | A3 payments design (Razorpay) |
