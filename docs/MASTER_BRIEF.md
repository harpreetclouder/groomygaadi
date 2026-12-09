# GroomyGaadi — Master Product Brief (verbatim requirements source)

> This is the product owner's original brief. It is the requirements source of truth.
> Decisions made after the brief are recorded in `/ARCHITECTURE_DECISIONS.md` and `/PRODUCT_REQUIREMENTS.md`
> (they override the brief where they conflict, e.g. backend language = Go).

---

## 1. PRODUCT IDENTITY

Brand: GroomyGaadi. Existing domain: not present in repo — kept configurable (`APP_BASE_URL`).
Initial launch geography: South Bangalore, India.
Business category: Professional doorstep car servicing and automotive repair management.
Market reference: GoMechanic is a market reference, NOT a design or product template.

### Product vision
GroomyGaadi provides professional car maintenance and repair services directly at customers' homes.
For routine servicing, maintenance and eligible repairs, a verified mechanic visits the customer's location.

For major repairs that cannot reasonably be performed at home:
1. Inspect the vehicle. 2. Document the issue. 3. Explain the recommended repair. 4. Obtain customer approval.
5. Arrange secure vehicle pickup. 6. Move the vehicle to the GroomyGaadi workshop. 7. Provide live status updates.
8. Complete repairs and quality inspection. 9. Deliver the vehicle back to the customer's doorstep.

The customer should never feel uncertain about what is happening to their vehicle.

### Core brand promise
"Your car. Your doorstep. Complete peace of mind."

Communicate: trust, professionalism, transparent pricing, verified mechanics, convenient doorstep service,
live service tracking, customer-approved repairs, on-time delivery, documented service history, service warranty.

A one-month warranty on eligible full-service packages must be supported by a clear, configurable warranty policy.
Never advertise warranty coverage for every possible repair without defining exclusions, eligibility and terms.

---

## 2. DESIGN DIRECTION — AUTOMOTIVE SERVICE IN 2075

NOT a typical AI-generated SaaS website. Do not create: generic AI landing layouts; purple/blue AI gradients;
random floating cards; generic dashboard templates; excessive rounded cards; generic car-service marketplace layouts;
repetitive three-column feature sections; stock-photo-heavy marketing pages; generic icons without a visual system.

Think: how an advanced automotive service company would present itself in 2075. A fusion of advanced automotive
engineering, premium vehicle ownership experiences, precision workshop instruments, high-end industrial design,
modern mobility interfaces, editorial typography, minimal functional interfaces.

Visual language to explore: graphite, warm off-white, metallic silver and a distinctive brand accent; technical
typography paired with elegant editorial typography; precision grid systems; instrument-panel-inspired data
presentation; subtle engineering diagrams; vehicle inspection visualizations; dynamic service timelines; vehicle
silhouettes and technical illustrations; strong typography hierarchy; restrained animation; meaningful
micro-interactions. Use real automotive imagery and carefully selected assets. Engineered, not generated.

Design principles: 1) Function before decoration. 2) Every interaction has a purpose. 3) Important information
immediately understandable. 4) Booking effortless. 5) Pricing visible before commitment. 6) Tracking obvious.
7) Trust indicators integrated into the experience. 8) Mobile is first-class.

Create a coherent design system BEFORE screens. Deliver: brand color tokens, typography system, spacing scale, grid
system, button system, form components, status indicators, motion guidelines, responsive breakpoints, iconography
guidelines.

---

## 3. PRODUCT MODULES — A. CUSTOMER EXPERIENCE

### 3.1 Homepage
Immediately explain what GroomyGaadi does. Primary actions: Book a service; Explore services; Track an existing booking.
Include: hero with strong visual concept; service categories; how doorstep servicing works; why trust GroomyGaadi;
mechanic verification process; transparent pricing explanation; warranty promise; customer testimonials; service
coverage in South Bangalore; FAQs; contact and support. Do not use fake testimonials, ratings or claims.

### 3.2 Customer authentication
Mobile number login; OTP verification; customer profile; saved addresses; multiple vehicles; booking history.
Use a proper OTP provider abstraction. Never implement fake production authentication.

### 3.3 Vehicle management
Multiple vehicles. Capture: registration number, brand, model, variant, manufacturing year, fuel type, transmission,
odometer reading, optional photos. Registration lookup through an authorized provider if available — never mandatory.

### 3.4 Service catalogue
Initial categories: 1) Periodic car servicing 2) General inspection 3) Engine oil and filter replacement
4) Battery inspection and replacement 5) Brake inspection and repair 6) AC inspection and servicing
7) Wheel and tyre services 8) Car diagnostics and electrical issues 9) Breakdown assistance
10) Car washing and detailing 11) Minor mechanical repairs 12) Pre-purchase vehicle inspection.

Each service: description; what's included; estimated duration; starting price or transparent pricing rule; doorstep
availability; workshop required; parts and consumables info; warranty eligibility; FAQs.
Admin configures prices. Never hardcode pricing into frontend components.

### 3.5 Smart booking engine (critical)
Steps: 1) Select vehicle 2) Select category 3) Select service/package 4) Describe problem 5) Upload photos/videos
6) Select location 7) Check serviceability 8) Show available dates/slots 9) Select slot 10) Transparent cost breakdown
11) Confirm booking 12) Send confirmation notifications.

Support: multiple vehicles; multiple service types; different durations; configurable slot capacity; mechanic
availability; service-area restrictions; buffer time between jobs; booking cut-off times; holidays/non-working days;
cancellation rules; rescheduling; failed booking recovery.
Prevent double booking using transactional backend logic. Do not rely only on frontend availability checks.

### 3.6 Live mechanic tracking (key differentiator)
After confirmation customer sees: assigned mechanic; profile + verification status; assigned job; scheduled time;
current job status; ETA; live location when mechanic enabled sharing; contact mechanic; contact support.

Doorstep states: BOOKING_CONFIRMED, MECHANIC_ASSIGNED, MECHANIC_ON_THE_WAY, MECHANIC_ARRIVED, VEHICLE_INSPECTION,
ESTIMATE_GENERATED, AWAITING_APPROVAL, SERVICE_IN_PROGRESS, QUALITY_CHECK, SERVICE_COMPLETED, PAYMENT_PENDING,
PAYMENT_COMPLETED.
Workshop states: PICKUP_SCHEDULED, VEHICLE_PICKED_UP, VEHICLE_AT_WORKSHOP, DIAGNOSTICS_IN_PROGRESS,
REPAIR_ESTIMATE_READY, REPAIR_APPROVED, REPAIR_IN_PROGRESS, QUALITY_INSPECTION, READY_FOR_DELIVERY,
OUT_FOR_DELIVERY, VEHICLE_DELIVERED.

Real-time event architecture (WebSockets or equivalent). Location sharing must: request permissions; be restricted
to active assigned jobs; stop when no longer necessary; respect privacy; handle network interruptions; show last
updated time; never display fake live location. Provide polling/graceful fallback.

### 3.7 Transparent inspection and estimate
Mechanic: start inspection; service-specific checklists; before photos; inspection videos; identify faults; record
observations; recommend repairs; add parts and labour costs; generate estimate.
Customer: approve; reject; ask for clarification; approve selected line items.
Never allow additional work without documented customer approval, except an explicitly configured emergency/safety
process. Audit history of every estimate revision and approval.

### 3.8 Payment and invoices
Online payments; UPI; cards; payment links; cash (if enabled by ops); advance payments; final invoice; itemized labour,
parts, taxes, discounts; receipts. Gateway through provider abstraction. Validate webhooks securely. Prevent duplicate
payments and duplicate order completion.

### 3.9 Service history and warranty
Customer sees: previous services; vehicle health records; inspection reports; parts replaced; invoices; mechanic info;
service photos; warranty details; next recommended maintenance date.
Warranty: start date; end date; covered items; exclusions; claim creation; claim status; resolution; admin approval.
Initial: one-month warranty on eligible full-service packages; exact terms configurable.

---

## 4. MECHANIC APPLICATION (separate, mobile-first; do not reuse customer dashboard)

Dashboard: today's jobs; upcoming; completed; earnings/compensation if applicable; availability status; performance
metrics; notifications.

Job workflow: 1) receive assignment 2) accept/reject within configured limits 3) view customer & vehicle 4) view
address 5) navigate 6) mark started journey 7) share location 8) notify arrival 9) start inspection 10) upload evidence
11) generate estimate 12) wait for approval 13) complete approved work 14) upload completion evidence 15) quality
checklist 16) submit job 17) capture customer confirmation.
Workshop jobs: request workshop transfer; document pickup condition; capture handover; update workshop status; record
repair progress; record final QC; schedule delivery.

Security: RBAC; only assigned jobs accessible; secure auth; device/session management; location permissions; audit
logs; no unauthorized modification of completed jobs; no access to other mechanics' customer data.

---

## 5. ADMIN AND OPERATIONS DASHBOARD (not a generic admin template)

Overview: today's bookings; upcoming; active jobs; mechanics working; unassigned; delayed; workshop vehicles; revenue;
pending payments; open warranty claims; complaints.
Booking management: view all; filter by date/area/service/status; assign; reassign; reschedule; cancel; escalate;
full history.
Mechanic management: add; verify documents; skills; working areas; availability; schedules; job completion;
performance; suspend/reactivate.
Service & pricing: add services; packages; labour charges; parts pricing; taxes; durations; warranty policies;
enable/disable; geographic availability.
Workshop: intake; inspection; job cards; repair estimates; approvals; parts allocation; technician assignment; repair
progress; QC; dispatch; delivery confirmation.
Support: complaints; refund requests; warranty claims; delayed bookings; disputes; communication history.
Analytics: revenue; booking conversion; category performance; mechanic utilization; avg job duration; cancellation
rates; repeat customers; satisfaction; warranty claim rates.

---

## 6. NOTIFICATION AND COMMUNICATION ENGINE (mandatory, business-critical)

Every booking triggers communication to customer and assigned mechanic. Event-driven architecture.
Customer channels: WhatsApp, SMS, optional email, in-app. Mechanic: WhatsApp, SMS, optional automated voice, app
notifications. Official WhatsApp Business Platform or authorized BSP only. Configurable provider adapters.

Customer workflow: booking confirmed; confirmation message; reminder 1 day before; 2 hours before; 30 min before;
mechanic assigned; journey started; approaching; arrived; inspection completed; estimate ready; work approved; work
started; work completed; payment confirmation; invoice issued; warranty info; feedback request.

Mechanic workflow: new job assigned; booking details; customer address; service details; appointment date/time;
customer contact (authorized access only); assignment reminder; upcoming appointment reminder;
rescheduled/cancelled; customer-approved additional work; job completion reminder.

Reminder scheduling: timezone Asia/Kolkata; configurable offsets; reschedule updates reminders; cancellation cancels
pending reminders; no duplicate reminders; retries with limits and backoff; delivery status tracking; dead-letter
handling; admin visibility into failures.

Voice: abstraction over authorized telephony (e.g. Exotel). Calls: assignment announcement; appointment reminder;
urgent schedule changes. No repeated unwanted calls. Respect consent and Indian telecom regulations.

Use an outbox pattern or equivalent. Never send a notification only from a frontend event handler. Booking
confirmation and notification delivery must be independently recoverable.

---

## 7. SOUTH BANGALORE SERVICEABILITY

Proposed (not guaranteed) launch areas: JP Nagar, Jayanagar, BTM Layout, Banashankari, Basavanagudi, Kumaraswamy
Layout, Arekere, Hulimavu, Bannerghatta Road, HSR Layout (subject to coverage), Sarjapur Road (subject to coverage).
Admin controls: active areas; pincodes; geo-fenced zones; mechanic coverage; travel charges; service restrictions;
slot capacity per area. Validate serviceability before showing slots. Do not assume a mechanic can serve every location
in a zone. Account for travel distance, job duration, traffic buffers and mechanic availability.

---

## 8. FUTURE FEATURES (architecture should allow; not MVP)
AMCs; subscriptions; roadside assistance; battery/tyre partnerships; pickup & drop; pre-purchase inspection; vehicle
health score; predictive maintenance reminders; digital service passport; fleet servicing; corporate programs;
referrals; memberships; family multi-vehicle accounts; workshop partner network; parts procurement & inventory;
support chat; mechanic rating; service QA. Build MVP first; do not over-engineer.

---

## 9–10. TEAM & SPRINTS
Agents: A0 Product Owner/Scrum Master (orchestrator); A1 UI/UX & brand; A2 Customer frontend; A3 Backend & domain;
A4 Mechanic app; A5 Admin & workshop ops; A6 Notifications; A7 QA, security, performance.
Task flow: BACKLOG → READY → IN_PROGRESS → REVIEW → TESTING → DONE. Nothing DONE without acceptance criteria.

Sprints: S0 discovery & architecture (approved blueprint) · S1 foundation · S2 booking & scheduling · S3 mechanic ops &
transparency · S4 workshop & payment · S5 trust & retention · S6 launch readiness.

Acceptance highlights — A1: coherent, distinctive, mobile-first, accessible. A2: real API integration; loading/error/
empty states; no fake confirmations. A3: validation, transactional booking, idempotency, RBAC, API docs, tests.
A4: mechanics complete workflow independently; only authorized jobs; network loss does not destroy progress.
A5: admin operates full lifecycle; auditable; server-side permissions. A6: confirmations to customer + mechanic;
reliable reminders; reschedule/cancel updates; no duplicates. A7: critical flows covered; no cross-customer exposure;
no double booking; no duplicate payment processing.

---

## 11. TECHNICAL REQUIREMENTS
Modular monolith. Bounded modules: Identity, Customers, Vehicles, ServiceCatalog, Pricing, Serviceability,
Scheduling, Bookings, Dispatch, Mechanics, Inspections, Estimates, Workshop, Payments, Notifications, Warranty,
Support, Analytics, Audit. Clean separation of domain logic, application services and infrastructure.

---

## 12. CRITICAL BUSINESS BOTTLENECKS (each needs: expected behaviour, system response, customer notification, admin
escalation, recovery mechanism, audit event — never silently fail)
1 Slot booked but no mechanic available · 2 Two customers same mechanic+time · 3 Mechanic rejects · 4 Mechanic doesn't
respond · 5 Mechanic unavailable after accepting · 6 Mechanic delayed (traffic) · 7 Mechanic loses connectivity ·
8 Customer changes address · 9 Customer cancels after assignment · 10 Major damage found · 11 Estimate rejected ·
12 Partial approval · 13 Parts unavailable · 14 Workshop repair overruns · 15 Pickup delayed · 16 Payment succeeded,
webhook delayed · 17 Duplicate payment · 18 WhatsApp fails · 19 SMS provider down · 20 Reminder fires after
cancellation · 21 Customer disputes work · 22 Warranty claim · 23 Job completed without evidence · 24 Customer
unreachable · 25 Address outside operational boundary.

---

## 13. SECURITY & COMPLIANCE
Secure OTP; RBAC + resource-level authz; rate limiting; input validation; secure uploads; webhook signature
validation; audit logs; encryption of sensitive data where appropriate; secrets management; location access
controls; data retention; backups; consent management; privacy policy and terms. Consider DPDP Act and
telecom/WhatsApp consent rules. Never expose customer phone/address to unauthorized mechanics.

---

## 14. CRITICAL E2E TESTS
T1 register → add vehicle → select service → slot → book → confirmation.
T2 admin assigns mechanic → mechanic gets WhatsApp/SMS → accepts.
T3 mechanic starts journey → customer sees tracking → arrives.
T4 inspect → evidence → estimate → customer approves → service starts.
T5 complete → QC → invoice → payment → warranty activation.
T6 major repair → approval → pickup → workshop → repair → QC → delivery.
T7 reschedule → old reminders cancelled → new reminders scheduled.
T8 cancel → mechanic notified → slot released per policy.
T9 duplicate payment webhook → processed once.
T10 warranty claim → admin review → resolved.

---

## 15. COORDINATION RULES
Specialized agents; one owner per task; dependencies before parallel work; shared interfaces/contracts agreed and
centrally managed; no simultaneous edits of the same files; agents report changed files, tests, blockers, status;
review before integration; run tests after integration; never mark incomplete work DONE; never fake integrations;
never commit secrets; never push to main; never weaken security/tests to pass a build.

## 16. DELIVERABLES
Customer app; mechanic app; admin dashboard; workshop management; backend APIs; DB schema + migrations; notification
engine; WhatsApp/SMS/voice adapters; payment integration; live tracking; test suites; API docs; env var docs;
deployment docs; backup & recovery docs; admin onboarding guide; mechanic onboarding guide; customer support workflow;
production launch checklist; final implementation matrix (Module | Status | Agent | Tests | Remaining blockers).

**Success = a customer in South Bangalore can book a car service, receive a verified mechanic at their doorstep, track
the service, approve every additional expense, pay transparently and receive a documented warranty — while the
GroomyGaadi operations team manages the complete process from one platform.**
