# GroomyGaadi — Product Requirements (MVP: South Bangalore)

Source brief: `docs/MASTER_BRIEF.md` (section refs `§n`). Architecture: `ARCHITECTURE_DECISIONS.md` (`ADR-n`).

## 1. Personas
| Persona | App | Goal |
|---|---|---|
| Customer (car owner, South Bangalore) | `apps/web` | Book fast, know the price up front, track the visit, approve every extra rupee, pay, keep records & warranty |
| Mechanic (verified field technician) | `apps/mechanic` | See today's jobs, reach the customer, document the work, get approvals, finish without paperwork friction |
| Dispatcher | `apps/ops` | Keep every booking assigned, on time and recovered when something goes wrong |
| Workshop manager | `apps/ops` | Run intake → job card → repair → QC → delivery for transferred vehicles |
| Support agent | `apps/ops` | Resolve complaints, disputes, refunds, warranty claims with full history |
| Finance | `apps/ops` | Reconcile payments, cash, refunds, invoices |
| Admin | `apps/ops` | Configure catalogue, pricing, zones, slots, policies, staff, mechanics |

## 2. MVP scope
**In:** all of §3.1–3.9, §4, §5 (analytics = core KPIs), §6 (WhatsApp/SMS/voice via adapters, in-app), §7, §12
scenarios, §13 controls, §14 tests.
**Out (architecture-ready only):** AMC/subscriptions, memberships, referrals, fleet/corporate, partner workshop
network, parts procurement/inventory beyond per-job part lines, support chat (tickets only), predictive maintenance
(rule-based "next service due" only), vehicle health score (inspection-derived checklist summary only).

## 3. User stories & acceptance criteria (MVP)
IDs map to `TASK_BOARD.md`.

### Identity & profile (§3.2)
- **US-ID-1** As a customer I log in with my mobile number and an OTP.
  AC: OTP via provider adapter; expiry 5 min; ≤5 attempts; resend cooldown; rate-limited; generic errors; session
  cookie httpOnly; logout + "sign out other devices".
- **US-ID-2** I manage my profile and saved addresses (label, line1/2, landmark, pincode, map pin).
  AC: pin required for serviceability; address edits never alter past bookings (snapshot).
- **US-ID-3** Staff and mechanics can only log in if an admin created their account. AC: unknown numbers get the
  same response as known ones; suspended accounts are refused and audited.

### Vehicles (§3.3)
- **US-VH-1** I add multiple vehicles (reg no, brand, model, variant, year, fuel, transmission, odometer, photos).
  AC: brand/model from catalogue (seeded, admin-editable); reg no normalized & unique per customer; lookup button
  only if a provider is configured; never mandatory.

### Catalogue & pricing (§3.4, ADR-014)
- **US-CAT-1** I browse 12 categories and services showing inclusions, duration, starting price or pricing rule,
  doorstep vs workshop, parts/consumables info, warranty eligibility, FAQs.
  AC: all from API; price shown for my selected vehicle segment when a vehicle is chosen; "from ₹X" otherwise.
- **US-CAT-2** Admin creates/edits services, packages, price rules, labour, parts, GST, durations, warranty policy,
  enable/disable, zone availability. AC: every change audited; price changes never mutate existing bookings.

### Serviceability (§7)
- **US-SV-1** Before seeing slots, my address is checked against active zones (geofence + pincode).
  AC: outside ⇒ clear message + "notify me when you launch here" (consented lead capture); travel charge shown.
- **US-SV-2** Admin manages zones (polygon/radius, pincodes, active flag, travel charge, slot capacity, restrictions)
  and mechanic coverage.

### Booking engine (§3.5, ADR-005)
- **US-BK-1** 12-step journey (vehicle → category → service → problem → media → location → serviceability → dates →
  slot → cost breakdown → confirm → notifications).
  AC: slots reflect holidays, cut-off, capacity, eligible mechanic availability incl. travel+buffer; selecting a slot
  creates a 10-min hold; confirm is idempotent and transactional; no confirmation screen without a committed booking;
  abandoned drafts resumable.
- **US-BK-2** Reschedule and cancel under a configurable policy (free window, fees). AC: reminders rescheduled/
  cancelled in the same transaction; mechanic notified; capacity released per policy.
- **US-BK-3** Address change before dispatch re-runs serviceability and assignment checks (§12-8).

### Dispatch & mechanics (§4, §5)
- **US-DP-1** Dispatcher sees unassigned bookings, suggested eligible mechanics (zone, skills, free window, distance)
  and assigns/reassigns. AC: overlap rejected by DB constraint; mechanic notified (app + WhatsApp/SMS, voice optional).
- **US-DP-2** Mechanic accepts/rejects within the configured window; no response ⇒ expiry ⇒ dispatcher alerted.
- **US-MC-1** Admin onboards mechanics (documents, verification status, skills, zones, schedule, suspend/reactivate).
  Only `VERIFIED` mechanics can be assigned; verification badge shown to customers.

### Tracking (§3.6, ADR-008)
- **US-TR-1** Customer sees live stage timeline, mechanic profile + verification, ETA and live location only while
  sharing is active; "last updated" always visible; polling fallback.

### Inspection & estimates (§3.7)
- **US-IN-1** Mechanic runs a service-specific checklist, uploads photos/videos, records faults and observations.
- **US-ES-1** Mechanic builds an estimate (labour/parts lines, GST, safety-critical flag). Customer approves all,
  some lines, rejects, or asks for clarification. AC: work on unapproved lines blocked server-side; every revision
  immutable once sent; approvals record actor, time, channel, IP/device; emergency/safety override requires
  dispatcher approval + reason + audit.

### Workshop (§3.6 workshop states, §5)
- **US-WS-1** Mechanic requests transfer → customer approves → pickup scheduled → condition documented at handover
  → intake → job card → diagnostics → repair estimate → approval → repair → QC → ready → delivery → delivered.

### Payments & invoices (§3.8)
- **US-PY-1** Pay by UPI/cards/netbanking (Razorpay Checkout) or payment link; cash only if enabled by ops and
  confirmed by finance. Advance payments supported per service config.
- **US-PY-2** GST invoice (labour/parts/taxes/discounts itemized, sequential FY numbering) + receipt.
  AC: webhook signature verified; event-id dedupe; order completion idempotent; reconciliation job for delayed
  webhooks; duplicate captures flagged for refund.

### History & warranty (§3.9)
- **US-HW-1** Customer sees per-vehicle service history, inspection reports, parts replaced, invoices, mechanic,
  photos, next recommended service.
- **US-HW-2** Eligible packages activate a warranty on payment completion (policy: duration, covered items,
  exclusions, terms version). Customer raises claims; admin reviews; resolution recorded.

### Notifications (§6, ADR-006)
- **US-NT-1** Every customer & mechanic notification in §6 is driven by domain events through the outbox; per-channel
  delivery tracking; WhatsApp → SMS fallback; retries/backoff/dead-letter visible in ops; consent respected; no
  duplicates; reminders at configurable offsets (default T-24h, T-2h, T-30m, Asia/Kolkata).

### Support & analytics (§5)
- **US-SP-1** Tickets for complaints, refunds, disputes, delays, warranty, linked to bookings with communication
  history. **US-AN-1** KPI views: revenue, conversion, category performance, utilization, avg duration,
  cancellation rate, repeat customers, CSAT, warranty claim rate.

## 4. Non-functional requirements
- Mobile-first; WCAG 2.2 AA; LCP < 2.5s on 4G for public pages; API p95 < 300ms for reads at MVP load.
- Security per §13 and ADR-011/012/013. DPDP: purpose-limited consent records, data export/delete requests via
  support workflow, retention policy (location trail 7 days, OTP records 30 days, audit 7 years — to confirm).
- Observability: structured logs with request id, health/readiness endpoints, job failure dashboard in ops.

## 5. Business decisions required from the product owner (seeded as DRAFT until confirmed)
| # | Decision | Draft default used in seed |
|---|---|---|
| B1 | Production domain(s) | `APP_BASE_URL` env; apps on `/`, `mechanic.`, `ops.` subdomains |
| B2 | Service prices per segment, labour rates, parts list | Placeholder "DRAFT" prices — not for launch |
| B3 | Warranty policy text, eligible packages, exclusions | 30 days on full-service packages; exclusions draft |
| B4 | Cancellation/reschedule fees & windows | Free until 2h before slot; then fee configurable (₹0 draft) |
| B5 | GST registration (legal name, GSTIN, address, SAC/HSN, rates) | Placeholders; invoices watermarked DRAFT |
| B6 | Launch zones, pincodes, geofences, travel charges | 11 proposed areas, radius geofences, flagged "verify" |
| B7 | Working hours, slot length, capacity, holidays, cut-off | 08:00–19:00, 60-min starts, cut-off 2h |
| B8 | Cash payments enabled? Advance payment rules? | Cash disabled; no advance |
| B9 | Mechanic compensation display | Hidden until defined |
| B10 | Provider accounts: MSG91 (DLT entity + templates), Meta WABA, Exotel, Razorpay, Google Maps | Sandbox adapters |
| B11 | Privacy policy, terms, warranty T&C legal review | Draft documents marked "pending legal review" |
| B12 | Real photography & logo | Interim AI-generated imagery, clearly replaceable |
