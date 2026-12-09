# GroomyGaadi — Critical Scenario Matrix (MASTER_BRIEF §12)

Owner: A7 (QA, security, performance) · Task: S0-07 · Status: **DRAFT for blueprint review (S0-08)**
Sources: `docs/MASTER_BRIEF.md` §3.5–3.9, §4, §6, §12–14 · `ARCHITECTURE_DECISIONS.md` ADR-004…016 · `PRODUCT_REQUIREMENTS.md`.
Companion: `docs/qa/TEST_STRATEGY.md` (how these tests are built and run).

---

## 0. Conventions (apply to every scenario)

### 0.1 Never silently fail
Every failure path must end in at least one **visible artefact**, and tests assert that artefact (not just "no crash"):
1. a synchronous RFC 9457 problem response with a stable `code` (ADR-009) that the UI renders as an actionable message;
2. a customer- or mechanic-visible timeline entry (in-app, derived from `domain_events`, ADR-007);
3. an **escalation** in the ops console with an SLA timer (§0.4);
4. a failed delivery / discarded River job visible in the ops "Jobs & deliveries" view (ADR-006).

### 0.2 Notation
- **Channels:** `WA` WhatsApp (approved template) · `SMS` (DLT template) · `Voice` (Exotel; urgent only, capped) ·
  `In-app` (timeline + realtime push on `booking:{id}` / `mechanic:{id}`, ADR-008) · `Push` (mechanic PWA notification).
  `WA→SMS` = WhatsApp first, SMS fallback on failure (US-NT-1).
- **Timing:** `T` = slot start (Asia/Kolkata). "Immediate" = notification job inserted in the same transaction as the
  state change; target delivery ≤ 60 s after commit.
- **tx** = one DB transaction containing state change + `domain_events` row + River job inserts (`InsertTx`, ADR-006).
  **Guarded update** = `UPDATE … WHERE state = $expected`, 0 rows ⇒ loud failure (ADR-004).
- Events in `code` are ADR-007 canonical. Items marked **†** (events, states, records, endpoints, error codes) are
  **proposed** and listed in §27 for A3 (A6 for notification items).
- All timers, windows, offsets and SLAs below are **draft defaults** stored as configuration data (ADR-014) and need
  product-owner confirmation (§29).

### 0.3 Notification classes (for fallback & TTL rules)
| Class | Examples | Fallback | TTL (`valid_until`†) |
|---|---|---|---|
| CRITICAL | booking confirmed/rescheduled/cancelled, mechanic assigned/changed, assignment offer, arrived, estimate ready, payment confirmation, duplicate-payment refund | WA→SMS; mechanic also Push (+Voice when P1) | until T (or 24 h for non-slot messages) |
| TIME_BOUND | T−24h / T−2h / T−30m reminders, journey started, delay update | WA→SMS | the moment it becomes obsolete (e.g. T for T−30m) |
| INFORMATIONAL | invoice issued, warranty info, feedback request | WA only, retry; no SMS fallback | 72 h |

### 0.4 Escalations (proposed record — §27)
An `escalations`† row: `kind, severity, booking_id, queue, status (OPEN → ACKNOWLEDGED → RESOLVED | AUTO_RESOLVED),
ack_due_at, resolve_due_at`. Opening one emits `escalation.opened`† and fans out on realtime `ops:dispatch` (or a
queue channel†). A River job scheduled at `ack_due_at` re-checks: still OPEN ⇒ `escalation.sla_breached`†, severity
bump, and WA→SMS to the next tier (ADMIN on-call). Escalations **auto-resolve** when the underlying condition clears
(e.g. an assignment is accepted), so dispatchers are not left with stale alerts.

| Queue | Role (ADR-011) | P1 ack SLA | P2 ack SLA | P3 ack SLA |
|---|---|---|---|---|
| DISPATCH | DISPATCHER | 5 min | 15 min | 2 h |
| WORKSHOP | WORKSHOP_MANAGER | 15 min | 1 h | 1 business day |
| SUPPORT | SUPPORT_AGENT | 15 min | 1 h | 4 business hours |
| FINANCE | FINANCE | 1 h | 4 business hours | 1 business day |
| PLATFORM | ADMIN | 15 min | 1 h | 1 business day |

Severity rule: **P1** if `T` (or the active job) is within 2 h or a customer is currently waiting; **P2** if within 24 h;
otherwise **P3**. Severity is recomputed when the SLA job runs, so an untouched P3 becomes P1 as `T` approaches.

---

## Summary

| # | Scenario | Primary owner module | Escalation | Test IDs |
|---|---|---|---|---|
| 1 | Slot booked but no mechanic available | Dispatch (Scheduling) | DISPATCH, P1–P3 by time-to-slot | SC-01-a…f |
| 2 | Two customers, same mechanic + time | Scheduling / Dispatch | None if blocked inline; SC-01 watchdog if left unassigned | SC-02-a…e |
| 3 | Mechanic rejects | Dispatch | DISPATCH, by time-to-slot | SC-03-a…f |
| 4 | Mechanic doesn't respond | Dispatch | DISPATCH, by time-to-slot | SC-04-a…e |
| 5 | Mechanic unavailable after accepting | Dispatch (Mechanics) | DISPATCH, usually P1/P2 | SC-05-a…e |
| 6 | Mechanic delayed (traffic) | Dispatch | DISPATCH P2 at 15 min late, P1 at 30 min / cascade | SC-06-a…e |
| 7 | Mechanic loses connectivity | Mechanics (+ mechanic PWA) | DISPATCH P2 after 10 min stale on active job | SC-07-a…e |
| 8 | Customer changes address | Bookings (+ Serviceability) | DISPATCH if assignment released | SC-08-a…g |
| 9 | Customer cancels after assignment | Bookings | FINANCE if refund fails; none otherwise | SC-09-a…e |
| 10 | Major damage found | Inspections → Workshop | WORKSHOP P2; SUPPORT P2 if safety-critical undecided | SC-10-a…d |
| 11 | Estimate rejected | Estimates | SUPPORT P3 only if safety-critical declined | SC-11-a…e |
| 12 | Partial approval | Estimates | None | SC-12-a…e |
| 13 | Parts unavailable | Workshop / Estimates | WORKSHOP P2 (slip > 24 h); DISPATCH P3 (follow-up visit) | SC-13-a…d |
| 14 | Workshop repair overruns | Workshop | WORKSHOP P2; SUPPORT P2 if overdue > 24 h | SC-14-a…d |
| 15 | Pickup delayed | Workshop (+ Dispatch) | DISPATCH + WORKSHOP P2; P1 if customer waiting | SC-15-a…d |
| 16 | Payment succeeded, webhook delayed | Payments | FINANCE P2 after 30 min unreconciled | SC-16-a…f |
| 17 | Duplicate payment | Payments | FINANCE P2; P1 if refund fails | SC-17-a…e |
| 18 | WhatsApp fails | Notifications | PLATFORM P2 on failure-rate / template pause | SC-18-a…f |
| 19 | SMS provider down | Notifications (+ Identity for OTP) | PLATFORM P1; DISPATCH P2 per undeliverable mechanic message | SC-19-a…e |
| 20 | Reminder fires after cancellation | Notifications (+ Bookings) | PLATFORM P2 only if invariant violated | SC-20-a…f |
| 21 | Customer disputes work | Support | SUPPORT P3 (+ FINANCE / ADMIN) | SC-21-a…e |
| 22 | Warranty claim | Warranty | SUPPORT P3 review; ADMIN on breach | SC-22-a…d |
| 23 | Job completed without evidence | Inspections (+ Bookings) | SUPPORT P3 QA review on waiver | SC-23-a…e |
| 24 | Customer unreachable | Dispatch / Support | SUPPORT P1 (mechanic waiting) | SC-24-a…e |
| 25 | Address outside operational boundary | Serviceability | DISPATCH only for already-booked/arrival cases | SC-25-a…e |

---

## SC-01 Slot booked but no mechanic available
- **Trigger / detection:** (a) *At confirm:* the confirm tx recomputes eligible mechanics free for the window (zone
  coverage, skills, `VERIFIED`, not suspended, working schedule, no overlapping PENDING_ACCEPTANCE/ACCEPTED assignment
  incl. travel + buffer). (b) *After confirm:* availability shrinks (leave, suspension, schedule edit, rejections).
  Detected by an immediate re-check job enqueued on every `mechanic.availability_changed`†, plus an
  `unassigned_watchdog`† periodic River job (every 5 min) that finds bookings in `BOOKING_CONFIRMED` with no ACCEPTED
  assignment past the assignment deadline (draft: T−12 h for future days; confirm + 30 min for same-day).
- **Expected behaviour:** a confirmed booking is never dropped or silently left unassigned; the customer keeps the
  slot until ops assigns or the customer chooses an alternative; no auto-cancel without the customer's choice.
- **System response:** (a) 409 `SLOT_UNAVAILABLE` with `alternatives[]` (next 3 feasible slots); hold released and
  `slot_capacity` untouched in the same tx. (b) open escalation `NO_MECHANIC_AVAILABLE`†; dispatcher suggestions widen
  to adjacent-zone mechanics (travel feasibility still enforced). If unresolved at T−2 h the dispatcher triggers
  "offer reschedule" (fee waived) — the reschedule uses the normal locked reschedule tx.
- **Customer notification:** (a) inline error + alternatives, no message. (b) nothing while ops is within deadline;
  at deadline `WA→SMS` + In-app "We're confirming your mechanic — update by HH:MM"; if reschedule offered, `WA→SMS`
  with a link to pick a priority slot.
- **Mechanic notification:** none (a replacement receives a normal offer).
- **Admin escalation:** DISPATCH, severity by time-to-slot; SLA breach → ADMIN.
- **Recovery:** assign (incl. adjacent zone), reschedule free, or cancel with full refund — `booking.cancelled`
  with reason `OPS_UNABLE_TO_SERVE`†.
- **Audit / events:** `booking.confirmed`, `escalation.opened`†, `assignment.offered`, `booking.rescheduled` /
  `booking.cancelled`; `audit_log` for every dispatcher action.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-01-a | integration | Given zone capacity 2 and the only eligible mechanic already reserved for the window, when a customer confirms, then 409 `SLOT_UNAVAILABLE` with alternatives and `slot_capacity.reserved` unchanged. |
| SC-01-b | integration | Given a confirmed booking with one eligible mechanic, when that mechanic is suspended, then a `NO_MECHANIC_AVAILABLE` escalation is OPEN after the re-check job runs. |
| SC-01-c | unit | Given T is 90 min away, when severity is computed, then P1; at 6 h, P2; at 30 h, P3. |
| SC-01-d | integration | Given an OPEN `NO_MECHANIC_AVAILABLE` escalation, when a mechanic accepts the booking, then the escalation is AUTO_RESOLVED. |
| SC-01-e | E2E | Given an unassigned booking past deadline, when the dispatcher offers reschedule, then the customer gets a WA in `sandbox_outbox` and reschedules with ₹0 fee. |
| SC-01-f | integration (concurrency) | Given 1 eligible mechanic covering zones Z1 and Z2, when customers confirm overlapping windows in Z1 and Z2 concurrently, then at most one confirm succeeds. **Blocked on risk R1 decision**; until then SC-01-b is the safety net. |

## SC-02 Two customers, same mechanic + time
- **Trigger / detection:** two layers, both in the DB (ADR-005). (1) *Capacity:* concurrent holds/confirms for the
  last unit of a `slot_capacity` row serialize on `SELECT … FOR UPDATE`; the loser sees `reserved = capacity`.
  (2) *Mechanic time:* concurrent assignments of one mechanic to overlapping `tstzrange(reserved_from, reserved_to)`
  violate the `assignments` exclusion constraint (SQLSTATE `23P01`). The same applies when a reschedule or address
  change recomputes an existing assignment's range.
- **Expected behaviour:** overlapping active assignments can never exist; the losing customer is immediately
  re-offered real alternatives; the losing dispatcher action is rejected inline with the conflicting window.
- **System response:** capacity loser → 409 `SLOT_UNAVAILABLE` + `alternatives[]` (re-offer). Assignment loser →
  `23P01` mapped to 409 `MECHANIC_TIME_CONFLICT`† (body includes the conflicting booking ref and window, never
  another customer's PII); booking remains in the unassigned queue; suggestions refresh via `ops:dispatch`.
  Reschedule into a window that conflicts with the current mechanic: the reschedule succeeds if capacity exists,
  the assignment is RELEASED (`reason=RESCHEDULED`) and the booking re-enters dispatch; the slot picker marks windows
  where the current mechanic is still free ("keep your mechanic").
- **Customer notification:** capacity loser: inline only. Reschedule that released the mechanic: In-app + `WA→SMS`
  "Mechanic will be confirmed for your new time".
- **Mechanic notification:** none for the losing attempt; released mechanic: Push + `WA→SMS` "Job GG-XXXX moved".
- **Admin escalation:** none for a single inline conflict; if the booking stays unassigned the SC-01 watchdog applies.
- **Recovery:** pick an alternative slot / assign another mechanic.
- **Audit / events:** winner only: `booking.held`/`booking.confirmed` or `assignment.offered`; losing staff attempt is
  recorded in `audit_log` with the problem `code` (no domain event).

| ID | Level | Given / When / Then |
|---|---|---|
| SC-02-a | integration (concurrency) | Given capacity 1 remaining, when 10 customers confirm in parallel, then exactly 1 succeeds, 9 get 409 `SLOT_UNAVAILABLE` with alternatives, and `reserved = capacity`. |
| SC-02-b | integration | Given mechanic M ACCEPTED 10:00–11:30, when M is assigned to a booking reserving 11:00–12:00, then 409 `MECHANIC_TIME_CONFLICT` and no new assignment row. |
| SC-02-c | integration (concurrency) | Given two dispatchers, when both assign M to overlapping windows simultaneously, then exactly one assignment exists and the other request is 409 (never 500). |
| SC-02-d | integration | Given windows [10:00,11:00) and [11:00,12:00), when both are assigned to M, then both succeed; and REJECTED/EXPIRED/RELEASED/COMPLETED rows never block a new assignment. |
| SC-02-e | E2E | Given two customer contexts on the last unit of a slot, when both confirm, then one sees the confirmation and the other sees "slot just taken" with alternatives and can book one of them. |

## SC-03 Mechanic rejects
- **Trigger / detection:** `POST /v1/mechanic/assignments/{id}/reject` (Idempotency-Key, `reason_code` ∈ TOO_FAR,
  SKILL_MISMATCH, PERSONAL, VEHICLE_ISSUE, OTHER + text) while PENDING_ACCEPTANCE.
- **Expected behaviour:** booking returns to the dispatch queue at once; the customer is unaffected if reassigned in
  time; rejections count in mechanic metrics.
- **System response:** guarded update PENDING_ACCEPTANCE → REJECTED (the exclusion constraint no longer covers it, so
  the window is free); booking stays `BOOKING_CONFIRMED` (stage becomes `MECHANIC_ASSIGNED` only on acceptance†);
  the assignment-expiry job is cancelled (`JobCancelTx`; if it still runs, its guarded update is a no-op); the
  rejecting mechanic is excluded from suggestions for this booking. Reject on ACCEPTED → 409
  `INVALID_STATE_TRANSITION`† (use SC-05). More than N rejections/day (draft 3) requires free-text reason and opens a
  P3 PLATFORM review item.
- **Customer notification:** none (customer has not been shown the mechanic). If still unassigned at deadline → SC-01.
- **Mechanic notification:** In-app confirmation; offer removed from the list.
- **Admin escalation:** DISPATCH `ASSIGNMENT_REJECTED`†, severity by time-to-slot; auto-resolves on next acceptance.
- **Recovery:** dispatcher reassigns (constraint-guarded).
- **Audit / events:** `assignment.rejected` (reason), `escalation.opened`†, `audit_log`.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-03-a | integration | Given a PENDING_ACCEPTANCE assignment, when the mechanic rejects with a reason, then status REJECTED, escalation OPEN, and the booking appears in the unassigned queue. |
| SC-03-b | integration | Given that rejected assignment, when the dispatcher assigns another mechanic to the same window, then 201. |
| SC-03-c | integration | Given a reject request, when it is replayed with the same Idempotency-Key, then the stored response is returned and only one `assignment.rejected` exists. |
| SC-03-d | integration | Given an ACCEPTED assignment, when the mechanic calls reject, then 409 `INVALID_STATE_TRANSITION`. |
| SC-03-e | unit | Given 3 rejections today, when a 4th arrives without free text, then 422 with field error. |
| SC-03-f | E2E | Given the ops board open, when the mechanic rejects in the PWA, then the booking appears under "Unassigned" within 5 s (realtime). |

## SC-04 Mechanic doesn't respond
- **Trigger / detection:** the `assignment.offered` tx inserts a River job `assignment_expire` (unique by assignment id)
  scheduled at `offered_at + acceptance_window` (draft 15 min; 5 min when T − now < 3 h) and a nudge job at 50 %.
- **Expected behaviour:** no assignment stays in limbo; late acceptance is refused; dispatcher alerted at expiry.
- **System response:** nudge job: still PENDING ⇒ reminder to mechanic. Expiry job: guarded update
  PENDING_ACCEPTANCE → EXPIRED; 0 rows ⇒ no-op (already decided). Accept after expiry ⇒ 409 `ASSIGNMENT_EXPIRED`†.
- **Customer notification:** none unless the SC-01 deadline passes.
- **Mechanic notification:** nudge: Push + `WA→SMS` (+ Voice if P1); at expiry Push "Offer expired".
- **Admin escalation:** DISPATCH `ASSIGNMENT_EXPIRED`†; expiry count feeds mechanic performance.
- **Recovery:** reassign (dispatcher may re-offer the same mechanic as a new assignment row).
- **Audit / events:** `assignment.expired`, `escalation.opened`†.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-04-a | integration (River) | Given an offer committed, then an `assignment_expire` job exists with `scheduled_at = offered_at + window` and a nudge at 50 %. |
| SC-04-b | integration | Given PENDING, when the expiry job runs, then EXPIRED + escalation; given ACCEPTED, then no-op and no event. |
| SC-04-c | integration (concurrency) | Given the window boundary, when accept and expiry run concurrently, then exactly one of ACCEPTED / EXPIRED results and the loser is 409 / no-op. |
| SC-04-d | integration | Given an offer replayed with the same Idempotency-Key, then only one nudge message is ever sent. |
| SC-04-e | E2E | Given the e2e acceptance window (60 s), when the mechanic ignores the offer, then ops shows an "Expired" escalation and `sandbox_outbox` holds exactly one nudge to the mechanic. |

## SC-05 Mechanic unavailable after accepting
- **Trigger / detection:** mechanic "Can't attend" (`POST /v1/mechanic/assignments/{id}/withdraw`†, reason) on
  ACCEPTED; dispatcher release after a call (`POST /v1/ops/assignments/{id}/release`†); admin suspends the mechanic or
  records leave covering accepted windows (bulk release in one tx).
- **Expected behaviour:** the customer never discovers it at the door; replacement prioritised; customer told only
  when it matters.
- **System response:** guarded ACCEPTED → RELEASED; booking stage regresses `MECHANIC_ASSIGNED`/`MECHANIC_ON_THE_WAY`
  → `BOOKING_CONFIRMED`† (allowed only via release); the released mechanic's reminders are cancelled; location
  ingestion for that assignment stops (ADR-008); suspension also revokes the mechanic's sessions (ADR-011).
- **Customer notification:** replacement accepted before T−2 h ⇒ one `WA→SMS` + In-app "Your mechanic is now X
  (verified)". No replacement by T−1 h ⇒ `WA→SMS` + In-app with options: wait / reschedule free / cancel with full refund.
- **Mechanic notification:** withdrawing mechanic: In-app confirmation. Replacement: urgent offer (Push + `WA→SMS`
  + Voice when P1).
- **Admin escalation:** DISPATCH `MECHANIC_WITHDREW`†, P1 inside 2 h; repeated withdrawals → PLATFORM P3 review.
- **Recovery:** reassign; ops-caused reschedule/cancel always fee-free (§29 D6).
- **Audit / events:** `assignment.released` (reason, actor), `booking.stage_changed`, replacement
  `assignment.offered`/`assignment.accepted`, `escalation.*`†, `audit_log`.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-05-a | integration | Given ACCEPTED at T−90 min, when the mechanic withdraws, then RELEASED, stage `BOOKING_CONFIRMED`, P1 escalation. |
| SC-05-b | integration | Given a mechanic with 3 future ACCEPTED assignments, when suspended, then all 3 RELEASED in one tx, 3 escalations, sessions revoked. |
| SC-05-c | integration | Given a replacement accepts, then exactly one "mechanic changed" customer notification (dedupe on booking + assignment). |
| SC-05-d | integration | Given a RELEASED assignment, when the old mechanic posts a location, then 403/409 and nothing stored. |
| SC-05-e | E2E | Given the mechanic withdraws in the PWA and the dispatcher reassigns, then the customer tracking page shows the new mechanic and `sandbox_outbox` has the change message. |

## SC-06 Mechanic delayed (traffic)
- **Trigger / detection:** `delay_watchdog`† (every 1 min, bookings in active window): (a) *late start* — stage
  `MECHANIC_ASSIGNED` and now > T − estimated travel − 10 min; (b) *ETA breach* — in `MECHANIC_ON_THE_WAY`, ETA from the
  Maps adapter (recomputed ≤ 1/min from pings) > T + grace (draft 15 min); (c) mechanic self-reports "Running late" +
  ETA; (d) *cascade* — the mechanic's previous job is still in progress past its `reserved_to`, putting the next
  ACCEPTED assignment at risk.
- **Expected behaviour:** the customer learns of a delay **before** the promised time passes, with an honest ETA or
  "ETA unavailable · last updated HH:MM"; no message spam.
- **System response:** booking `delay_band`† ∈ {0–15, 15–30, 30–60, >60 min}; one notification per band *increase*
  (unique key booking + band); ETAs from the sandbox maps adapter are labelled approximate (ADR-012); no fabricated ETA.
- **Customer notification:** In-app ETA always; `WA→SMS` on entering ≥ 15 min band with revised ETA; at ≥ 30 min the
  message includes options: wait / reschedule free / cancel free.
- **Mechanic notification:** Push at late-start detection ("Start your journey for GG-XXXX").
- **Admin escalation:** DISPATCH P2 at ≥ 15 min late; P1 at ≥ 30 min or on cascade risk; dispatcher may reassign (SC-05).
- **Recovery:** reassign a closer mechanic, reschedule free, cancel free; delay minutes recorded for on-time KPIs.
- **Audit / events:** `booking.delay_detected`† (band, eta, source, leg), `escalation.*`†, then
  `booking.rescheduled` / `booking.cancelled` if chosen.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-06-a | unit | Given band transitions 0→15→30→15→30, when notifications are evaluated, then exactly two are emitted (entering 15 and 30). |
| SC-06-b | integration | Given ETA stub returns T+20 min, then one WA queued and a P2 escalation; further pings with the same band queue nothing. |
| SC-06-c | integration | Given no ping for 5 min, then the tracking API returns `eta=null`, `location_stale=true`, `last_updated_at` (no fake ETA). |
| SC-06-d | integration | Given job A in `SERVICE_IN_PROGRESS` past `reserved_to`, then a cascade escalation is opened for the mechanic's next assignment. |
| SC-06-e | E2E | Given the mechanic's geolocation far from the customer, then the tracking page shows the revised ETA and "last updated", and `sandbox_outbox` has one delay message. |

## SC-07 Mechanic loses connectivity
- **Trigger / detection:** server: no location ping / heartbeat for > 3× the ping interval (draft 30 s ⇒ stale after
  90 s) on an active leg. PWA: failed fetches / `offline` event.
- **Expected behaviour:** no work is lost; the customer sees an honest stale state; ops is involved only if prolonged.
- **System response:** server derives staleness from `last_seen_at`†; tracking responses include
  `location_stale` + `last_updated_at`; never interpolate. PWA (ADR-010): each mutation is stored in the IndexedDB
  outbox with a client-generated Idempotency-Key and client timestamp, shown with per-item sync state, replayed FIFO
  per job on reconnect. The server applies guarded transitions; duplicates return the stored response; conflicts
  (job reassigned or cancelled meanwhile) return 409/404 and the item is marked CONFLICT — **kept, never discarded** —
  and raises a DISPATCH escalation. Server stores `client_occurred_at`† next to server time; the timeline labels
  items "recorded offline at HH:MM".
- **Customer notification:** In-app "Location temporarily unavailable · last updated HH:MM". No WA/SMS for blips; if
  the ETA promise is at risk, SC-06 applies.
- **Mechanic notification:** PWA banner "Offline — N changes waiting to sync"; then "All changes synced" or a conflict card.
- **Admin escalation:** DISPATCH P2 `MECHANIC_SIGNAL_LOST`† after 10 min stale on an active job (dispatcher phones the
  mechanic via masked number); auto-resolves when pings resume.
- **Recovery:** automatic replay; dispatcher resolves conflict items; mechanic can always call support.
- **Audit / events:** replayed mutations emit their normal events (with `client_occurred_at`); `escalation.*`† when the
  threshold is crossed; transient loss creates no domain event.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-07-a | integration | Given an active leg and a 100 s ping gap, then tracking returns `location_stale=true` with the last timestamp and no ETA. |
| SC-07-b | E2E (offline) | Given the PWA offline, when the mechanic starts inspection, completes checklist items and adds 2 photos, reloads, then goes online, then server state matches and each mutation was applied once, in order. |
| SC-07-c | E2E (lost ack) | Given the server applies a mutation but the response is dropped, when the PWA retries with the same key, then one domain event exists and the UI shows synced. |
| SC-07-d | E2E | Given the mechanic offline, when the dispatcher cancels the booking and the mechanic reconnects, then the queued item shows as CONFLICT (not discarded) and a DISPATCH escalation exists. |
| SC-07-e | integration | Given 10 min stale on an active job, then escalation OPEN; when pings resume, then AUTO_RESOLVED. |

## SC-08 Customer changes address
- **Trigger / detection:** `PATCH /v1/me/bookings/{id}/address`† with `version` (ADR-009) and Idempotency-Key†.
  Self-serve allowed until the earlier of T−2 h or `MECHANIC_ON_THE_WAY`; afterwards 409 `ADDRESS_CHANGE_NOT_ALLOWED`†
  with a support contact.
- **Expected behaviour:** the new address is validated exactly as a new booking would be (serviceability, zone
  capacity, mechanic travel feasibility); the slot is kept when feasible; the price change (travel charge) is shown
  and accepted before commit.
- **System response (one tx):** serviceability (`ST_Covers` + pincode) → 422 `NOT_SERVICEABLE` leaves everything
  unchanged (SC-25). If zone changes: lock both `slot_capacity` rows `FOR UPDATE` **in deterministic id order** (no
  deadlock), new `reserved+1` (409 `SLOT_UNAVAILABLE` + alternatives if full), old `reserved−1`. New address snapshot
  version (past snapshots retained). If an assignment exists: recompute `reserved_from/to` with new travel; exclusion
  violation ⇒ assignment RELEASED (`reason=ADDRESS_CHANGED`) and re-dispatch; otherwise kept. Reminders are **not**
  invalidated by an address change (see risk R2).
- **Customer notification:** inline result; In-app + `WA→SMS` "Address updated" (with price delta if any).
- **Mechanic notification:** Push + `WA→SMS` "Address changed for GG-XXXX" (address itself visible only per ADR-011).
- **Admin escalation:** DISPATCH (severity by time-to-slot) only if the assignment was released.
- **Recovery:** re-dispatch; alternatives offered when the new zone is full (original booking untouched).
- **Audit / events:** `booking.address_changed` (old/new zone ids, snapshot ids — no raw address in payload),
  `assignment.released` if applicable, `escalation.*`†.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-08-a | integration | Given same zone and mechanic still feasible, then assignment kept, `booking.address_changed` emitted, mechanic notified. |
| SC-08-b | integration | Given a new zone with no capacity, then 409 `SLOT_UNAVAILABLE` with alternatives and booking + both capacity rows unchanged. |
| SC-08-c | integration | Given a new zone with capacity, then old `reserved−1` and new `reserved+1` atomically. |
| SC-08-d | integration | Given longer travel causing overlap with the mechanic's next job, then assignment RELEASED and a DISPATCH escalation opened. |
| SC-08-e | integration | Given stage `MECHANIC_ON_THE_WAY`, then 409 `ADDRESS_CHANGE_NOT_ALLOWED`. |
| SC-08-f | integration | Given PENDING reminders, when the address changes, then the reminders still dispatch at their times (regression guard for R2). |
| SC-08-g | integration (concurrency) | Given bookings swapping between zones Z1↔Z2 concurrently, then no deadlock surfaces as 500 and capacity sums stay consistent. |

## SC-09 Customer cancels after assignment
- **Trigger / detection:** `POST /v1/me/bookings/{id}/cancel` (Idempotency-Key, reason) at `MECHANIC_ASSIGNED` or
  `MECHANIC_ON_THE_WAY`. Fee quote first via `GET /v1/me/bookings/{id}/cancellation-quote`†. Policy (B4 draft): free
  until T−2 h, then configurable fee (₹0 draft); at/after `MECHANIC_ARRIVED` cancel only via support — 409
  `CANCELLATION_NOT_ALLOWED`† (§29 D1).
- **Expected behaviour:** fee shown before commit; mechanic told immediately; capacity released per policy; every
  pending reminder stops.
- **System response (one tx):** guarded status → `CANCELLED`†; `slot_capacity` row `FOR UPDATE`, `reserved−1`
  (resale still subject to booking cut-off in slot search); assignment PENDING_ACCEPTANCE/ACCEPTED → RELEASED;
  `scheduled_reminders` PENDING → CANCELLED + `JobCancelTx` for their jobs (SC-20); location sharing stops; refund job
  if an advance was paid; fee recorded as an invoice line if > 0.
- **Customer notification:** In-app immediately; `WA→SMS` cancellation confirmation (+ refund details).
- **Mechanic notification:** Push + `WA→SMS` immediately; + Voice if `MECHANIC_ON_THE_WAY` (urgent change, §6).
- **Admin escalation:** none normally; DISPATCH info item if the mechanic was en route (redeploy); FINANCE P2 if the
  refund job is discarded.
- **Recovery:** refund retries via River; failed refund → FINANCE.
- **Audit / events:** `booking.cancelled` (reason, `fee_paise`, `cancelled_by`), `assignment.released`,
  `payment.refunded` (on provider confirmation).

| ID | Level | Given / When / Then |
|---|---|---|
| SC-09-a | integration | Given `MECHANIC_ASSIGNED`, when cancelled, then in one tx: CANCELLED, `reserved−1`, assignment RELEASED, all PENDING reminders CANCELLED, their River jobs `cancelled`, customer + mechanic notifications inserted. |
| SC-09-b | integration | Given a cancel, when replayed with the same key, then identical response and one `booking.cancelled`. |
| SC-09-c | unit | Given policy free until T−2 h, then fee at T−3 h = 0, at T−1 h = configured fee, at exactly T−2 h = 0 (boundary inclusive, to confirm). |
| SC-09-d | integration | Given `MECHANIC_ARRIVED`, then 409 `CANCELLATION_NOT_ALLOWED`. |
| SC-09-e | E2E | = T8 (TEST_STRATEGY §3). |

## SC-10 Major damage found
- **Trigger / detection:** during `VEHICLE_INSPECTION` the mechanic marks a finding `requires_workshop` and/or
  `safety_critical`, then requests transfer (`POST /v1/mechanic/bookings/{id}/workshop-transfer`†).
- **Expected behaviour:** customer gets documented evidence, a plain explanation, the estimate/diagnostic approach and
  pickup option; nothing moves without approval; an unsafe vehicle is flagged clearly.
- **System response:** `inspection.submitted` (evidence minimums enforced, SC-23); estimate including pickup/delivery
  and diagnostic lines → `estimate.sent`; stages `ESTIMATE_GENERATED` → `AWAITING_APPROVAL`. On approval: booking
  `service_mode` DOORSTEP → WORKSHOP†, stage `PICKUP_SCHEDULED`, pickup assignment (`kind=PICKUP`†) under the same
  exclusion constraint. Declining a safety-critical item requires explicit customer acknowledgement (recorded) — 422
  `SAFETY_ACK_REQUIRED`† otherwise; booking then completes base scope or closes with the disclosed inspection fee.
- **Customer notification:** `WA→SMS` + In-app "Inspection report ready" linking to evidence and approval screen.
- **Mechanic notification:** In-app decision result; if approved, pickup/handover checklist.
- **Admin escalation:** WORKSHOP P2 `TRANSFER_REQUESTED`† (intake capacity); SUPPORT P2 if safety-critical and
  undecided after 30 min (call the customer).
- **Recovery:** estimate stays open until expiry† so the customer can decide later; "ask for clarification" → SUPPORT.
- **Audit / events:** `inspection.submitted`, `workshop.transfer_requested`, `estimate.sent`, `estimate.decided`,
  `booking.stage_changed`, `workshop.stage_changed`.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-10-a | integration | Given an inspection without required photos, when transfer is requested, then 422 `EVIDENCE_REQUIRED`. |
| SC-10-b | integration | Given the customer approves the transfer, then stage `PICKUP_SCHEDULED` and a PICKUP assignment guarded by the exclusion constraint. |
| SC-10-c | integration | Given a safety-critical line, when declined without acknowledgement, then 422 `SAFETY_ACK_REQUIRED`; with it, the decision stores actor, time, IP, device. |
| SC-10-d | E2E | Part of T6. |

## SC-11 Estimate rejected
- **Trigger / detection:** `POST /v1/me/estimates/{id}/decision` `{decision: REJECTED, revision_id, version}` (Idempotency-Key).
- **Expected behaviour:** rejected work is never performed or invoiced; the base booked scope (immutable price snapshot,
  ADR-014) continues; only fees disclosed at booking may be charged.
- **System response:** `estimate.decided` (REJECTED). Starting or completing any estimate line is blocked server-side
  (422 `ESTIMATE_NOT_APPROVED`). Booking proceeds with base scope, or to `PAYMENT_PENDING` for the disclosed
  inspection/visit fee, or closes at ₹0. A decision on a superseded revision → 409 `STALE_VERSION`†.
- **Customer notification:** In-app confirmation; WA "Decision recorded — declined items saved as recommendations".
- **Mechanic notification:** Push + In-app immediately: "Customer declined — complete base scope / wrap up".
- **Admin escalation:** none by default; SUPPORT P3 follow-up call if a safety-critical line was declined (§29 D5).
- **Recovery:** customer may approve later through a revision while the booking is open; declined items appear in
  vehicle history as recommendations (§3.9).
- **Audit / events:** `estimate.decided`, `booking.stage_changed`; decision record (actor, time, channel, IP/device — US-ES-1).

| ID | Level | Given / When / Then |
|---|---|---|
| SC-11-a | integration | Given a rejected estimate, when the mechanic starts an estimate line, then 422 `ESTIMATE_NOT_APPROVED`. |
| SC-11-b | integration | Given a rejection, when the invoice is generated, then it contains only base scope and disclosed fees. |
| SC-11-c | integration | Given revision r2 sent, when the customer decides on r1, then 409 `STALE_VERSION`. |
| SC-11-d | unit | Given a decision, then the record carries actor, channel, IP, device and a hash of the revision content. |
| SC-11-e | E2E | Given the customer rejects on web, then the mechanic PWA shows "declined" within 5 s (WS) or 20 s (polling). |

## SC-12 Partial approval
- **Trigger / detection:** decision `APPROVED_PARTIAL`† with `approved_line_ids`.
- **Expected behaviour:** only approved lines are actionable and billable; totals and GST computed server-side; the
  customer can approve more lines later.
- **System response:** line statuses APPROVED / DECLINED†; approved scope stored immutably per decision; mechanic
  checklist shows approved lines only; completing an unapproved line → 422 `ESTIMATE_NOT_APPROVED`; any client-sent
  prices or totals are ignored (server recomputes from the revision snapshot); invoice = base + approved-and-completed lines.
- **Customer notification:** In-app summary with new total; WA "Approved 2 of 4 items — new total ₹X".
- **Mechanic notification:** Push + In-app with the approved list.
- **Admin escalation:** none.
- **Recovery:** additive decision on the same revision, or a new revision.
- **Audit / events:** `estimate.decided` (approved_line_ids, total_paise).

| ID | Level | Given / When / Then |
|---|---|---|
| SC-12-a | unit | Given 4 lines with GST rates, when 2 are approved, then totals in integer paise equal the sum of the 2 line snapshots with the documented rounding rule. |
| SC-12-b | integration | Given partial approval, when the mechanic completes an unapproved line, then 422; an approved line succeeds. |
| SC-12-c | integration | Given a second decision approving one more line, then approved scope is the union and the invoice includes it. |
| SC-12-d | integration | Given a decision payload carrying a `total_paise` or line price, then 400 (schema rejects read-only fields, SEC-17) and stored totals are unchanged. |
| SC-12-e | E2E | Part of T4. |

## SC-13 Parts unavailable
- **Trigger / detection:** doorstep: mechanic marks an approved line `parts_unavailable`† (no stock / wrong part).
  Workshop: job-card part allocation `PARTS_AWAITED`† with supplier ETA, or the ETA passes.
- **Expected behaviour:** customer told promptly with options; no substitute with a different spec or price without
  re-approval.
- **System response:** doorstep line → DEFERRED†; options: follow-up visit (linked booking, visit fee waived per
  policy†), workshop transfer (SC-10), or drop the line from billable scope. Substitute part ⇒ `estimate.revised` →
  `estimate.sent` → new decision required. Workshop: job-card hold reason `PARTS_AWAITED`†, `promised_ready_at`
  revised ⇒ `workshop.eta_revised`†.
- **Customer notification:** `WA→SMS` + In-app with options and revised ETA.
- **Mechanic notification:** In-app; follow-up visit goes through normal assignment.
- **Admin escalation:** WORKSHOP P2 when `promised_ready_at` slips > 24 h; DISPATCH P3 to schedule a doorstep follow-up.
- **Recovery:** follow-up booking with priority slot; parts arrive → `REPAIR_IN_PROGRESS` resumes.
- **Audit / events:** `estimate.revised`, `estimate.decided`, `workshop.stage_changed`, `workshop.eta_revised`†,
  `booking.follow_up_created`†.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-13-a | integration | Given a substitute part at a different price, then work on it is blocked until a new decision approves it. |
| SC-13-b | integration | Given a DEFERRED line, when invoicing, then the line is excluded. |
| SC-13-c | integration | Given a follow-up booking, then it links to the parent, has the visit fee waived and reserves capacity normally. |
| SC-13-d | integration | Given a workshop ETA revision, then one customer message per revision and a WORKSHOP escalation once slip > 24 h. |

## SC-14 Workshop repair overruns
- **Trigger / detection:** `workshop_watchdog`† (every 15 min): job card in `REPAIR_IN_PROGRESS` / `QUALITY_INSPECTION`
  with now > `promised_ready_at` − 2 h (at risk) or > `promised_ready_at` (overdue). Cost overrun: labour/parts beyond
  the approved estimate.
- **Expected behaviour:** customer informed before the promised time passes; cost never exceeds the approved amount
  without new approval.
- **System response:** at-risk ⇒ workshop manager alert; overdue ⇒ manager must set a new `promised_ready_at` with
  reason (`workshop.eta_revised`†). Cost overrun ⇒ `estimate.revised` + approval. Invoice generation is guarded: total
  > approved total (incl. tax) ⇒ 422 `INVOICE_EXCEEDS_APPROVAL`†.
- **Customer notification:** `WA→SMS` + In-app per ETA revision (max one per revision).
- **Mechanic notification:** n/a (workshop technicians work through ops).
- **Admin escalation:** WORKSHOP P2 at risk; SUPPORT P2 when overdue > 24 h or on a second revision.
- **Recovery:** revised ETA; courtesy measures per policy (§29 D6).
- **Audit / events:** `workshop.eta_revised`†, `workshop.stage_changed`, `estimate.revised`/`estimate.decided`, `escalation.*`†.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-14-a | integration | Given `promised_ready_at` passed without revision, then an escalation exists (never silent). |
| SC-14-b | integration | Given an invoice above the approved total, then 422 `INVOICE_EXCEEDS_APPROVAL`. |
| SC-14-c | integration | Given an ETA revision without reason, then 422; with reason, then one customer message queued. |
| SC-14-d | unit | Given boundary times, then at-risk / overdue classification is correct at −2 h and 0. |

## SC-15 Pickup delayed
- **Trigger / detection:** `PICKUP_SCHEDULED` with a pickup window; the pickup assignment not on the way by window
  start − travel, ETA breach on the pickup leg, or the pickup mechanic withdraws. Same logic for the delivery leg
  (`OUT_FOR_DELIVERY`). Reuses SC-06 detection with `leg=PICKUP|DELIVERY`.
- **Expected behaviour:** honest revised window; a missed window is rescheduled with customer confirmation; the vehicle
  never moves without a documented handover.
- **System response:** delay bands as SC-06; missed window ⇒ new pickup window proposed, stage stays
  `PICKUP_SCHEDULED` until the customer confirms; `VEHICLE_PICKED_UP` requires handover checklist + photos + customer
  confirmation.
- **Customer notification:** `WA→SMS` + In-app with revised window and options.
- **Mechanic notification:** Push reminders to the pickup/delivery mechanic.
- **Admin escalation:** DISPATCH + WORKSHOP P2; P1 if the customer is waiting > 30 min.
- **Recovery:** reassign leg; reschedule pickup/delivery.
- **Audit / events:** `booking.delay_detected`† (leg), `workshop.stage_changed`, `assignment.released`/`assignment.offered`.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-15-a | integration | Given a pickup leg late start, then escalation + one customer message. |
| SC-15-b | integration | Given a missed pickup window, then a new window is recorded and requires customer confirmation; stage unchanged until then. |
| SC-15-c | integration | Given `VEHICLE_PICKED_UP` without handover checklist/photos/confirmation, then 422 `EVIDENCE_REQUIRED`. |
| SC-15-d | E2E | T6 variant with delayed pickup. |

## SC-16 Payment succeeded, webhook delayed
- **Trigger / detection:** customer completes Razorpay Checkout; the client posts `razorpay_order_id`,
  `razorpay_payment_id`, `razorpay_signature` to `POST /v1/me/payments/{order_id}/verify`†; the provider webhook
  (`payment.captured` / `order.paid`) is delayed or lost.
- **Expected behaviour:** the customer sees a truthful state quickly; the booking completes **exactly once** whichever
  path arrives first; completion never depends solely on the webhook or solely on the client.
- **System response:**
  1. *Client verification:* constant-time HMAC-SHA256 check of the client signature (order id + payment id, key secret);
     valid ⇒ server fetches the payment from the provider API (authoritative); captured ⇒ `ApplyCapture`; otherwise
     status PROCESSING†.
  2. *Webhook:* signature verified on the **raw body** with the webhook secret; dedupe on provider event id
     (`provider_webhook_events`†); then `ApplyCapture`.
  3. *`ApplyCapture(provider_payment_id)`* — single idempotent path: unique `(provider, provider_payment_id)`; guarded
     payment order → PAID; guarded booking `PAYMENT_PENDING` → `PAYMENT_COMPLETED`; inserts invoice, warranty-activation
     and notification jobs in the same tx. Second caller ⇒ no-op returning current state.
  4. *Reconciliation job*†: every 5 min, orders ATTEMPTED/PROCESSING older than 10 min are fetched from the provider and
     applied; unresolved after 30 min ⇒ FINANCE escalation.
- **Customer notification:** UI shows "Payment received" only from server state. If verify fails or times out: "We're
  confirming your payment — please don't pay again" while polling `GET /v1/me/payments/{id}`†. Exactly one `WA→SMS`
  payment confirmation + invoice, emitted by `ApplyCapture`.
- **Mechanic notification:** Push "Payment received" (closes the doorstep job / releases vehicle at delivery).
- **Admin escalation:** FINANCE P2 `PAYMENT_UNRECONCILED`†; P1 if vehicle delivery is blocked on it.
- **Recovery:** reconciliation job; finance manual reconcile with provider reference (audited).
- **Audit / events:** `payment.captured` (once), `booking.stage_changed`, `invoice.issued`, `warranty.activated`;
  invalid client signature ⇒ security event in `audit_log`.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-16-a | integration | Given a valid client signature and no webhook ever, then `PAYMENT_COMPLETED` and one `payment.captured`. |
| SC-16-b | integration | Given the webhook first, when the client verifies later, then verify returns PAID and no second event. |
| SC-16-c | integration | Given neither path arrives, when the reconciliation job runs against a sandbox "captured" payment, then it is applied once. |
| SC-16-d | integration | Given an invalid client signature, then 400 `PAYMENT_SIGNATURE_INVALID`†, state unchanged, security audit row; a later valid webhook still captures. |
| SC-16-e | integration (concurrency) | Given verify and webhook concurrently, then exactly one capture applied. |
| SC-16-f | E2E | T5 with sandbox webhook mode `delay=60s`: UI shows "confirming", then paid; one confirmation message. |

## SC-17 Duplicate payment
- **Trigger / detection:** a second capture for a booking whose amount due is already settled (double tap, two tabs,
  payment link + checkout both paid, retry after unclear state). Detected inside `ApplyCapture`.
- **Expected behaviour:** never a second completion or invoice; the excess is refunded and the customer is told.
- **System response:** *Prevention:* one open payment order per (booking, purpose) — partial unique index†; order
  creation is idempotent and returns the existing open order; after PAID, new order ⇒ 409
  `PAYMENT_ALREADY_COMPLETED`†; outstanding payment links cancelled by job (best effort). *Detection:* capture
  recorded with `allocation=EXCESS`† and `payment.duplicate_detected`† (not `payment.captured`, so completion consumers
  cannot double-process); refund job with provider idempotency (auto vs finance approval — §29 D3).
- **Customer notification:** `WA→SMS` + In-app "We received a duplicate payment of ₹X — refund initiated", then again on
  `payment.refunded`.
- **Mechanic notification:** none.
- **Admin escalation:** FINANCE P2 `DUPLICATE_PAYMENT`†; auto-resolves on refund; P1 if the refund job is discarded.
- **Recovery:** refund (auto or finance-approved); manual refund path audited.
- **Audit / events:** `payment.duplicate_detected`†, `payment.refunded`.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-17-a | integration | Given an open order, when order creation is called with a different key, then the same order is returned. |
| SC-17-b | integration | Given two different provider payments captured for one booking, then the second is EXCESS, a refund job exists, one invoice and one stage transition. |
| SC-17-c | integration | Given checkout already PAID, when the payment link is also paid, then EXCESS + refund. |
| SC-17-d | integration | Given the refund job retried, then exactly one refund exists in the sandbox payment ledger. |
| SC-17-e | E2E | Given two tabs pay (sandbox), then the UI shows one payment + refund notice and `sandbox_outbox` has the refund message. |

## SC-18 WhatsApp fails
- **Trigger / detection:** (a) sync API error — transient (5xx, timeout, 429) vs permanent (recipient not on WhatsApp,
  template paused/rejected, parameter mismatch); (b) async status webhook `failed` (Meta signature header verified);
  (c) no `delivered` receipt within 5 min for CRITICAL/TIME_BOUND classes.
- **Expected behaviour:** critical messages reach the person via another channel; nothing duplicated; failures visible.
- **System response:** `notification_deliveries`† row per (notification, channel), status QUEUED → SENT → DELIVERED /
  READ / FAILED (monotonic). Transient ⇒ River retry with backoff (max 5). Permanent / async failed / receipt timeout
  ⇒ SMS fallback enqueued **once** (unique key notification + SMS) for CRITICAL/TIME_BOUND classes (§0.3). In-app
  timeline is written regardless of channel outcome. Template paused/rejected ⇒ PLATFORM escalation.
- **Customer notification:** SMS fallback; In-app unaffected.
- **Mechanic notification:** same fallback; assignment offers also Push (+ Voice when P1).
- **Admin escalation:** PLATFORM P2 when WA failure rate > 20 % over 10 min or any template is paused; each discarded
  delivery listed in the ops deliveries view.
- **Recovery:** fallback; admin retry from the dead-letter view (TTL-checked — expired messages are not resent; audited).
- **Audit / events:** delivery records; `notification.delivery_failed`†, `notification.fallback_sent`†,
  `notification.dead_lettered`† (A6 to decide event vs record only).

| ID | Level | Given / When / Then |
|---|---|---|
| SC-18-a | integration | Given sandbox WA permanent error, then delivery WA=FAILED and exactly one SMS=SENT. |
| SC-18-b | integration | Given 2 transient errors then success, then 3 attempts and no SMS. |
| SC-18-c | integration | Given an async `failed` status after SENT, then one SMS fallback; a duplicate status webhook sends nothing more. |
| SC-18-d | integration | Given a WA status webhook with an invalid signature, then 401 and no status change. |
| SC-18-e | integration | Given status updates out of order (delivered before sent), then final status DELIVERED. |
| SC-18-f | E2E | Given WA fault mode `down`, then booking confirmation arrives as SMS in `sandbox_outbox` and the ops deliveries view shows the WA failure. |

## SC-19 SMS provider down
- **Trigger / detection:** MSG91 timeouts / 5xx; provider health monitor† marks SMS DEGRADED when failure ratio
  > 50 % over 5 min (draft).
- **Expected behaviour:** OTP login degrades gracefully; transactional traffic routes to WhatsApp where possible;
  nothing is lost silently; obsolete messages are not sent late.
- **System response:** OTP send failure ⇒ 503 `OTP_DELIVERY_FAILED`† offering WhatsApp authentication template if
  enabled (ADR-011); rate-limit counters still increment (anti-pumping). Transactional SMS retries with backoff;
  messages past `valid_until`† are marked EXPIRED (recorded, not sent). Mechanic-critical messages also go via Push
  (+ Voice). When every channel fails for a CRITICAL mechanic message ⇒ DISPATCH escalation so a human calls.
- **Customer notification:** OTP screen explains and offers alternative; other messages via WA + In-app.
- **Mechanic notification:** Push / Voice; dispatcher calls if needed.
- **Admin escalation:** PLATFORM P1 on DEGRADED (logins affected), once per outage; DISPATCH P2 per undeliverable
  CRITICAL mechanic message.
- **Recovery:** retries drain on recovery; secondary SMS provider is a PO decision (§29 D7).
- **Audit / events:** delivery records; auth security events for failed OTP sends; `escalation.*`†.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-19-a | integration | Given SMS `down`, when OTP is requested, then 503 `OTP_DELIVERY_FAILED`, audit event, and the rate-limit counter incremented. |
| SC-19-b | integration | Given WA authentication template enabled, when SMS is down, then OTP can be sent via WA. |
| SC-19-c | integration | Given a T−30m reminder still queued at T, then it is EXPIRED and never sent, and visible in the deliveries view. |
| SC-19-d | integration | Given SMS and WA both down, when a mechanic offer is sent, then Push attempted and a DISPATCH P2 escalation opened. |
| SC-19-e | integration | Given failure ratio crosses threshold repeatedly within one outage, then exactly one PLATFORM escalation. |

## SC-20 Reminder fires after cancellation
- **Trigger / detection:** a cancel or reschedule commits while a reminder job is due or already fetched by a worker.
- **Expected behaviour:** no reminder for a cancelled or superseded schedule ever reaches a person.
- **System response:** cancel/reschedule tx: `UPDATE scheduled_reminders SET status='CANCELLED' WHERE booking_id=$1
  AND status='PENDING'` + `JobCancelTx` for each job; reschedule also inserts new reminders with the new schedule
  version. Reminder worker (own tx): `SELECT … FOR UPDATE` on its `scheduled_reminders` row; requires `PENDING`, booking
  active, and `reminder.booking_version` = booking **schedule version** (R2); then marks DISPATCHED† and inserts the
  delivery jobs in the same tx; otherwise marks SKIPPED† with reason (no-op). The row lock serializes worker vs cancel:
  whichever commits first wins.
- **Customer notification:** only the cancellation/reschedule message; never a stale reminder.
- **Mechanic notification:** same rule for mechanic reminders.
- **Admin escalation:** none in normal operation; a daily invariant job† raises PLATFORM P2 if any DISPATCHED reminder
  belongs to a booking cancelled before the dispatch time.
- **Recovery:** n/a (prevention); SKIPPED counts visible per reason.
- **Audit / events:** `booking.cancelled` / `booking.rescheduled`; reminder status history.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-20-a | integration | Given 3 PENDING reminders, when cancelled, then all CANCELLED and their River jobs in state `cancelled`. |
| SC-20-b | integration | Given a reminder job already fetched, when cancel commits first, then the worker marks SKIPPED and inserts no delivery. |
| SC-20-c | integration | Given a reschedule, then old reminders CANCELLED, new ones at new T−24h/−2h/−30m (Asia/Kolkata), and running an old job manually ⇒ SKIPPED. |
| SC-20-d | integration (concurrency) | Given worker and cancel racing ×200 iterations, then the invariant holds: never a DISPATCHED reminder for a booking cancelled before that dispatch committed. |
| SC-20-e | unit | Given a booking at T−1 h, then only the T−30m reminder is created (past offsets skipped); DST-free IST math verified with runner TZ=UTC. |
| SC-20-f | E2E | = T7 (and the cancel part of T8). |

## SC-21 Customer disputes work
- **Trigger / detection:** "Report a problem" on a completed booking within the dispute window (draft 7 days†), or a
  support agent opens one from a call ⇒ `support.ticket_opened` (category DISPUTE).
- **Expected behaviour:** immediate acknowledgement; evidence preserved; outcome recorded; customer kept informed.
- **System response:** ticket linked to booking with an auto-assembled evidence bundle (estimate revisions + decisions
  with actor/IP, checklist, before/after media, timeline, location trail if retained). An **evidence hold**† is set so
  retention purges (location trail 7 days, ADR-008) skip held items. Refund outcomes need FINANCE.
- **Customer notification:** In-app + `WA→SMS` acknowledgement with ticket ref; message on each status change and resolution.
- **Mechanic notification:** In-app notice + request for statement (no customer PII beyond the ADR-011 window).
- **Admin escalation:** SUPPORT P3 (ack 4 business hours, §0.4); FINANCE for refunds; ADMIN for misconduct.
- **Recovery:** rework (linked ₹0 booking), partial/full refund, conversion to warranty claim (SC-22), or rejection with reasons.
- **Audit / events:** `support.ticket_opened`, `support.ticket_updated`, `payment.refunded`, `booking.follow_up_created`†;
  `audit_log` for every agent action.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-21-a | integration | Given customer B, when disputing customer A's booking, then 404. |
| SC-21-b | integration | Given a dispute, when the retention job runs after 7 days, then the held location trail and media remain. |
| SC-21-c | integration | Given a booking completed 10 days ago, then 422 `DISPUTE_WINDOW_CLOSED`† with support contact in the problem detail. |
| SC-21-d | integration | Given a refund outcome, when performed by SUPPORT_AGENT, then 403; by FINANCE, then refund job created. |
| SC-21-e | E2E | Given a customer dispute, then support sees the evidence bundle, resolves with rework, and the customer receives the resolution message. |

## SC-22 Warranty claim
- **Trigger / detection:** `POST /v1/me/warranties/{id}/claims`† (covered item, description, media).
- **Expected behaviour:** eligibility checked server-side against the policy terms version; transparent outcome with
  reasons; covered rework at no cost.
- **System response:** validate warranty ACTIVE, claim date within [start, end], item covered and not excluded; one
  open claim per (warranty, item) — partial unique index† ⇒ 409. Claim states OPEN → UNDER_REVIEW → APPROVED / REJECTED
  → RESOLVED†. Approval creates a linked rework booking (₹0 for covered lines) through the normal locked booking flow.
- **Customer notification:** In-app + `WA→SMS` on open, decision (with reason) and resolution.
- **Mechanic notification:** rework via normal assignment; original mechanic informed (In-app).
- **Admin escalation:** SUPPORT P3 review (decision SLA 2 business days); breach ⇒ ADMIN.
- **Recovery:** rejected ⇒ customer can dispute (SC-21).
- **Audit / events:** `warranty.claim_opened`, `warranty.claim_updated`†, `warranty.claim_resolved`.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-22-a | unit | Eligibility matrix: expired, excluded item, non-eligible package, terms version mismatch ⇒ correct `WARRANTY_NOT_ELIGIBLE`† reason. |
| SC-22-b | integration | Given an open claim for an item, when a second claim for it is opened, then 409. |
| SC-22-c | integration | Given approval, then a ₹0 rework booking exists with capacity reserved. |
| SC-22-d | E2E | = T10. |

## SC-23 Job completed without evidence
- **Trigger / detection:** mechanic submits QC / completion (`SERVICE_IN_PROGRESS` → `QUALITY_CHECK` →
  `SERVICE_COMPLETED`, or workshop `QUALITY_INSPECTION` → `READY_FOR_DELIVERY`) lacking the evidence required by the
  service's policy (data, ADR-014): minimum before/after photos, checklist items, QC checklist.
- **Expected behaviour:** impossible by default; exceptions explicit, approved, audited and visible to the customer.
- **System response:** guard counts `media` by purpose in VERIFIED state (ADR-013 `complete` passed type/size check) and
  checklist completion ⇒ 422 `EVIDENCE_REQUIRED`† listing what is missing. Offline: the PWA orders the completion
  mutation after its media uploads and keeps it queued ("waiting for photos to upload") if rejected. Override:
  `POST /v1/ops/bookings/{id}/evidence-waiver`† by DISPATCHER with reason ⇒ flag, QA review item, and the customer
  report states "Evidence not captured: <reason>". Completed jobs are immutable for mechanics (409).
- **Customer notification:** completion message only after a valid completion; report shows evidence or the waiver note.
- **Mechanic notification:** inline list of missing evidence.
- **Admin escalation:** SUPPORT P3 QA review per waiver; > 3 waivers/week per mechanic ⇒ PLATFORM review.
- **Recovery:** upload missing evidence, or waiver.
- **Audit / events:** `booking.stage_changed` (only valid transitions), `booking.evidence_waived`†, `audit_log`.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-23-a | integration | Given 0 AFTER photos, when completing, then 422 `EVIDENCE_REQUIRED` naming the missing items. |
| SC-23-b | integration | Given media created but never `complete`d (or failed verification), then it does not count. |
| SC-23-c | integration | Given a waiver by MECHANIC, then 403; by DISPATCHER with reason, then completion allowed and flagged. |
| SC-23-d | integration | Given a completed booking, when the mechanic edits the checklist, then 409. |
| SC-23-e | E2E | Given offline completion queued behind uploads, then completion succeeds only after uploads finish. |

## SC-24 Customer unreachable
- **Trigger / detection:** (a) at `MECHANIC_ARRIVED` the mechanic taps "Customer not responding"
  (`POST /v1/mechanic/bookings/{id}/customer-unreachable`†); (b) `AWAITING_APPROVAL` with no decision for 20 min;
  (c) delivery leg: customer absent at `OUT_FOR_DELIVERY`.
- **Expected behaviour:** structured wait and contact attempts; **never implicit approval**; mechanic not stuck
  indefinitely; outcome recorded.
- **System response:** (a) wait timer (draft 15 min) as a scheduled River job; contact sequence: masked Voice call
  (if supported) + `WA→SMS` "Your mechanic is waiting at …"; at timer end the dispatcher chooses extend or no-show ⇒
  `booking.cancelled` reason `CUSTOMER_NO_SHOW`† (fee per B4), assignment closed, mechanic freed. (b) reminders at
  +10 and +20 min; mechanic continues base scope only; at window end pending lines become EXPIRED† (decision
  `EXPIRED`, system actor). (c) vehicle returns to workshop; delivery rescheduled with customer.
  Voice is capped: max 1 call per trigger and 2 per booking per day ("no repeated unwanted calls", §6).
- **Customer notification:** Voice + `WA→SMS` + In-app.
- **Mechanic notification:** In-app timer and instructions; release notice.
- **Admin escalation:** SUPPORT P1 for (a)/(c) (someone is waiting); SUPPORT P2 for (b).
- **Recovery:** customer responds ⇒ resume; reschedule per policy.
- **Audit / events:** `booking.customer_unreachable`†, `booking.cancelled`, `estimate.decided` (EXPIRED)†.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-24-a | integration | Given an unreachable report, then Voice + WA jobs inserted, wait-timer job scheduled, SUPPORT P1 escalation. |
| SC-24-b | integration | Given no decision in 20 min, then pending lines EXPIRED and work on them returns 422. |
| SC-24-c | integration | Given a no-show decision, then fee computed per policy, capacity and assignment released. |
| SC-24-d | integration | Given repeated unreachable reports, then Voice calls never exceed the cap. |
| SC-24-e | E2E | Given the mechanic reports unreachable, then ops shows a P1 escalation and `sandbox_outbox` has Voice + WA entries. |

## SC-25 Address outside operational boundary
- **Trigger / detection:** serviceability check (`/v1/public/serviceability`, pin + pincode) fails `ST_Covers` on
  active zones; re-validated at hold/confirm (zone may be deactivated in between) and on address change (SC-08); a zone
  deactivated with future bookings; mechanic finds on arrival that the pin is wrong (actual location outside zone).
- **Expected behaviour:** clear message **before** slots are shown; consented lead capture; no booking ever confirmed
  outside an active zone; already-booked customers affected by zone changes handled by ops.
- **System response:** 422 `NOT_SERVICEABLE` (slots endpoint refuses the address); lead capture requires an explicit
  consent record (purpose, text version — DPDP)†; hold/confirm re-check inside the tx ⇒ 422 and capacity untouched;
  zone deactivation shows affected future bookings and requires per-booking decision (honour / reschedule / cancel)
  before it commits†; arrival mismatch ⇒ mechanic flags `LOCATION_MISMATCH`† ⇒ DISPATCH P1. Pin is authoritative over
  pincode (§29 D9).
- **Customer notification:** inline message + "Notify me when you launch here". Zone deactivation: `WA→SMS` + In-app with options.
- **Mechanic notification:** arrival mismatch: In-app instructions from dispatcher.
- **Admin escalation:** none for prospects; DISPATCH for affected bookings and arrival mismatch.
- **Recovery:** reschedule/cancel (fee-free) for affected bookings; lead list for expansion.
- **Audit / events:** `booking.cancelled` / `booking.rescheduled` for affected bookings; zone change in `audit_log`;
  lead consent record.

| ID | Level | Given / When / Then |
|---|---|---|
| SC-25-a | integration | Given a pin outside every active polygon, then 422 `NOT_SERVICEABLE` and the slots endpoint refuses that address. |
| SC-25-b | integration | Given a zone deactivated between hold and confirm, then confirm 422 and capacity rolled back. |
| SC-25-c | integration | Given a pin exactly on a polygon edge, then serviceable (`ST_Covers` includes boundary). |
| SC-25-d | integration | Given lead capture without consent, then 422; with consent, a consent record with purpose and text version is stored. |
| SC-25-e | E2E | Given a Whitefield (560066) address, then the customer sees the not-serviceable message, no slots, and can join the waitlist. |

---

## 26. Cross-scenario invariants (SQL checks)
Run after every integration concurrency suite, after each E2E run and k6 run, and nightly on staging. Any violation
fails the run (CI) or raises PLATFORM P2 (staging/production).

| ID | Invariant |
|---|---|
| I1 | For every `slot_capacity` row, `reserved` = count of HELD/CONFIRMED bookings consuming it, and `reserved ≤ capacity`. |
| I2 | No two PENDING_ACCEPTANCE/ACCEPTED assignments of one mechanic overlap (DB-guaranteed; verified anyway). |
| I3 | Every CONFIRMED booking with T < now + 12 h has an ACCEPTED assignment or an OPEN escalation. |
| I4 | No DISPATCHED reminder belongs to a booking cancelled/rescheduled before the dispatch committed. |
| I5 | Each `(provider, provider_payment_id)` is applied once; for PAID bookings, sum of APPLIED captures = invoice total; EXCESS captures have a refund or an OPEN FINANCE escalation. |
| I6 | Every invoice line traces to the base price snapshot or an APPROVED estimate line. |
| I7 | No `SERVICE_COMPLETED` / `READY_FOR_DELIVERY` without required evidence or a waiver. |
| I8 | Every discarded River job and FAILED CRITICAL delivery is visible in the ops view (count match). |
| I9 | Every OPEN escalation past `ack_due_at` is marked breached. |
| I10 | `audit_log` and `domain_events` row counts never decrease (append-only). |

## 27. Proposed additions for A3 (A6 where noted)
Not present in ADRs; A3 owns `docs/architecture/DOMAIN_MODEL.md` and decides final names.

**States / fields**
- Booking `status` orthogonal to stage: `HELD, CONFIRMED, CANCELLED, HOLD_EXPIRED, CLOSED` (§3.6 stages have no held/cancelled).
- Stage rules: `MECHANIC_ASSIGNED` set on `assignment.accepted` (not on offer); regression
  `MECHANIC_ASSIGNED`/`MECHANIC_ON_THE_WAY` → `BOOKING_CONFIRMED` only via release.
- Booking `service_mode` DOORSTEP | WORKSHOP; `delay_band`; versioned address snapshots; `evidence_waived`; `follow_up_of`.
- `schedule_version` on booking (bumped only by reschedule) — used by reminder checks instead of aggregate `version` (R2).
- Assignment `kind` DOORSTEP | PICKUP | DELIVERY (same exclusion constraint); `reason_code` on reject/release.
- Estimate decision types: `APPROVED_ALL, APPROVED_PARTIAL, REJECTED, CLARIFICATION_REQUESTED, EXPIRED`; line status
  `PROPOSED, APPROVED, DECLINED, EXPIRED, DEFERRED, COMPLETED`; `safety_ack` on decisions; estimate `expires_at`.
- Reminder status `PENDING, DISPATCHED, CANCELLED, SKIPPED(+reason)`.
- Payment order `CREATED, ATTEMPTED, PROCESSING, PAID, FAILED, EXPIRED`; capture `allocation` APPLIED | EXCESS.
- Job card hold reason (`PARTS_AWAITED`, …), `promised_ready_at`.
- Warranty claim `OPEN, UNDER_REVIEW, APPROVED, REJECTED, RESOLVED`.
- Mechanic `last_seen_at`; domain events / mechanic mutations carry `client_occurred_at`.
- Notification `class` and `valid_until`; delivery status monotonic (A6).

**Events**
`booking.hold_expired`, `booking.delay_detected`, `booking.customer_unreachable`, `booking.evidence_waived`,
`booking.follow_up_created`, `mechanic.availability_changed`, `escalation.opened|acknowledged|sla_breached|resolved`,
`workshop.eta_revised`, `payment.duplicate_detected`, `payment.reconciled`, `warranty.claim_updated`;
A6: `notification.delivery_failed`, `notification.fallback_sent`, `notification.dead_lettered` (or delivery-record only).

**Records**
`escalations`; `idempotency_keys` (scoped by principal + key, request hash, IN_PROGRESS/COMPLETED, stored response,
24 h); `provider_webhook_events` (provider, event_id unique, signature_valid, processed_at); unique
`(provider, provider_payment_id)`; partial unique "one open payment order per booking + purpose"; partial unique
"one open warranty claim per warranty + item"; `notification_deliveries` (A6); provider health status; evidence hold
on media / location trail; consent records for lead capture.

**Endpoints**
`GET /v1/me/bookings/{id}/cancellation-quote` · `PATCH /v1/me/bookings/{id}/address` (Idempotency-Key required) ·
`POST /v1/me/payments/{order_id}/verify` · `GET /v1/me/payments/{id}` · `POST /v1/me/warranties/{id}/claims` ·
`POST /v1/mechanic/assignments/{id}/withdraw` · `POST /v1/mechanic/bookings/{id}/workshop-transfer` ·
`POST /v1/mechanic/bookings/{id}/customer-unreachable` · `POST /v1/ops/assignments/{id}/release` ·
`POST /v1/ops/bookings/{id}/evidence-waiver` · `GET /v1/ops/escalations` + `…/{id}/acknowledge` + `…/{id}/resolve` ·
`GET /v1/ops/deliveries` (failures/DLQ) + `…/{id}/retry`.
Test-only (`/v1/test/*`, mounted only when `APP_ENV ∈ {local,test}`, token-protected — TEST_STRATEGY §9):
sandbox messages query, payment simulation (captured/failed, webhook delay/duplicate/never), provider fault
injection, run-due-jobs for a booking. Sandbox payments adapter needs a test checkout that produces a correctly
signed callback so the real verify path runs.

**Error codes** (stable `code`): `MECHANIC_TIME_CONFLICT, ASSIGNMENT_EXPIRED, INVALID_STATE_TRANSITION, STALE_VERSION,
HOLD_EXPIRED, IDEMPOTENCY_KEY_REUSED (422), IDEMPOTENCY_IN_PROGRESS (409), ADDRESS_CHANGE_NOT_ALLOWED,
CANCELLATION_NOT_ALLOWED, EVIDENCE_REQUIRED, SAFETY_ACK_REQUIRED, INVOICE_EXCEEDS_APPROVAL, PAYMENT_SIGNATURE_INVALID,
PAYMENT_ALREADY_COMPLETED, OTP_DELIVERY_FAILED, WARRANTY_NOT_ELIGIBLE, DISPUTE_WINDOW_CLOSED, RATE_LIMITED`.

## 28. Risks found in the ADRs
| ID | Risk | Suggested mitigation |
|---|---|---|
| R1 | ADR-005 serializes only per `slot_capacity` row. The mechanic-pool check is not serialized across zones or across different slot starts with overlapping job windows, so two confirms can both pass while only one mechanic can serve (SC-01-f). | Create a provisional PENDING assignment inside the confirm tx (exclusion constraint serializes), or take an advisory lock per (mechanic pool, date); otherwise accept and rely on the SC-01 watchdog. A3 + PO decision. |
| R2 | ADR-006 reminders compare `booking_version`; ADR-004 bumps `version` on **every** mutation, so an address/notes/stage change silently turns valid reminders into no-ops. | Dedicated `schedule_version`, or re-create reminders on every version bump. |
| R3 | Holds consume capacity (ADR-005) ⇒ slot hoarding/DoS by scripted holds. | Holds require an authenticated customer; cap active holds per customer (1) and per IP; rate-limit. |
| R4 | No Redis (ADR-006) ⇒ in-memory rate limits are per instance. | Postgres-backed counters for OTP/auth/payment limits; in-memory only for coarse limits. |
| R5 | OpenAPI **3.1** (ADR-001) with `oapi-codegen` / `kin-openapi` (ADR-002): 3.1 support in these tools is limited — to verify in an S1 spike. Contract tests depend on it. | Spike in S1; fall back to a 3.0.3-compatible spec subset if needed. |
| R6 | ADR-010 on iOS: no Background Sync, script storage eviction for non-installed web apps, web push only for home-screen apps. | Replay on app open/`online`; require install; call `navigator.storage.persist()`; device checklist. |
| R7 | Razorpay can emit several events for one payment (e.g. `payment.captured`, `order.paid`); event-id dedupe alone is insufficient. | Idempotency keyed on `provider_payment_id` in `ApplyCapture`. |
| R8 | ADR-009 does not scope Idempotency-Key per principal ⇒ cross-user response replay. | Key uniqueness on (principal, key). |
| R9 | `sandbox_outbox` holds plaintext OTPs and PII. | Never in production DB (table absent or empty — startup check); short retention in non-prod. |
| R10 | With subdomains (B1), SameSite=Lax treats `mechanic.`/`ops.` as same-site; a `Domain=` cookie would leak across apps. | Host-only cookies (no `Domain`), `__Host-` prefix in prod, exact-match Origin check per app. |
| R11 | 7-day location-trail retention (ADR-008) can destroy dispute evidence. | Evidence hold (SC-21). |
| R12 | Exclusion range does not grow when a job overruns `reserved_to`; the next offer may overlap real work. | Cascade detection (SC-06-d); optionally extend `reserved_to` on overrun (conflict ⇒ escalate). |
| R13 | Not every provider callback is signed (DLRs, voice status). | Treat unsigned callbacks as hints: secret path token + verify via provider API fetch. Check each provider's docs in S2. |
| R14 | TASK_BOARD schedules T5 (includes warranty, S5) in S4 and T7/T8 (features in S2) in S5 ⇒ late defect discovery. | T7/T8 at API level in S2 and UI in S3; T5 warranty step added in S5. |
| R15 | Staff/finance/admin authenticate with SMS OTP only (SIM-swap risk) for high-impact actions (refunds, pricing). | Second factor for ADMIN/FINANCE (§29 D8). |

## 29. Decisions needed from the product owner
| ID | Decision | Draft used here |
|---|---|---|
| D1 | Cancellation stages & fees; no-show fee (B4) | Self-serve until `MECHANIC_ARRIVED`; free until T−2 h; ₹0 fee |
| D2 | Timers & SLAs: acceptance window, delay bands/grace, unreachable wait, dispute window, claim SLA, escalation SLAs (§0.4) | As stated in each scenario |
| D3 | Duplicate payment: auto-refund or finance approval | Auto-refund, FINANCE notified |
| D4 | May support record an estimate approval given by phone? (channel=PHONE + reason + recording) | Not allowed until decided |
| D5 | Safety-critical decline: mandatory acknowledgement + follow-up call? | Yes / yes (P3) |
| D6 | Ops-caused reschedule always free; compensation for delays/overruns? | Free; no compensation |
| D7 | Secondary SMS provider for failover | None |
| D8 | Second factor for ADMIN/FINANCE logins | Recommended |
| D9 | Serviceability: pin authoritative vs pincode | Pin authoritative; pincode as pre-check |
| D10 | MVP load assumptions for performance tests | TEST_STRATEGY §6 |
| D11 | Automated voice: quiet hours, consent | Voice only for P1, 08:00–21:00 IST |
| D12 | OTP restricted to Indian mobile numbers (+91) | Yes |
| D13 | Payment reminders paused while a dispute is open? | Paused |
