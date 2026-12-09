# GroomyGaadi — Endpoint Inventory (Sprints 3–5)

Sprint 1–2 endpoints are fully specified in `packages/contracts/openapi/openapi.yaml`.
Per ADR-018, each later sprint opens by detailing its endpoints from this inventory before implementation.

| Sprint | Method | Path | operationId | Audience | Purpose | Idempotency-Key |
|---|---|---|---|---|---|---|
| S3 | POST | `/v1/realtime/ticket` | `realtimeIssueTicket` | Any auth | 60s single-use WS ticket | N |
| S3 | GET | `/v1/realtime` | `realtimeConnect` | Ticket | WebSocket upgrade (`booking:{id}`, `mechanic:{id}`, `ops:dispatch`) | N |
| S3 | POST | `/v1/mechanic/jobs/{assignment_id}/start-journey` | `mechanicStartJourney` | Mechanic | Transition to `MECHANIC_ON_THE_WAY` | Y |
| S3 | POST | `/v1/mechanic/jobs/{assignment_id}/arrive` | `mechanicMarkArrived` | Mechanic | Transition to `MECHANIC_ARRIVED` | Y |
| S3 | POST | `/v1/mechanic/jobs/{assignment_id}/locations` | `mechanicPostLocations` | Mechanic | Batch GPS pings (active sharing only) | Y |
| S3 | POST | `/v1/mechanic/jobs/{assignment_id}/inspection/start` | `mechanicStartInspection` | Mechanic | Start inspection, stop location sharing | Y |
| S3 | PUT | `/v1/mechanic/inspections/{inspection_id}/items` | `mechanicUpsertInspectionItems` | Mechanic | Save checklist items + media | Y |
| S3 | POST | `/v1/mechanic/inspections/{inspection_id}/submit` | `mechanicSubmitInspection` | Mechanic | Submit inspection (requires before-evidence) | Y |
| S3 | POST | `/v1/mechanic/bookings/{booking_id}/estimates` | `mechanicCreateEstimate` | Mechanic | Create/revise estimate draft | Y |
| S3 | POST | `/v1/mechanic/estimates/{revision_id}/send` | `mechanicSendEstimate` | Mechanic | Freeze revision and send to customer | Y |
| S3 | POST | `/v1/mechanic/bookings/{booking_id}/qc` | `mechanicSubmitQc` | Mechanic | Submit QC + completion evidence + customer confirm | Y |
| S3 | GET | `/v1/me/bookings/{booking_id}/tracking` | `meGetBookingTracking` | Customer | Live/polling tracking state + mechanic ETA | N |
| S3 | GET | `/v1/me/bookings/{booking_id}/estimates` | `meListEstimates` | Customer | View estimate revisions & lines | N |
| S3 | POST | `/v1/me/estimates/{revision_id}/decide` | `meDecideEstimate` | Customer | Approve all/partial, reject, or ask clarification | Y |
| S4 | POST | `/v1/mechanic/bookings/{booking_id}/workshop-transfer` | `mechanicRequestWorkshopTransfer` | Mechanic | Request workshop transfer | Y |
| S4 | POST | `/v1/me/workshop-transfers/{transfer_id}/decide` | `meDecideWorkshopTransfer` | Customer | Approve/decline workshop transfer | Y |
| S4 | POST | `/v1/mechanic/transfers/{transfer_id}/handover` | `mechanicRecordHandover` | Mechanic | Record pickup/delivery condition + photos | Y |
| S4 | POST | `/v1/ops/workshop/transfers/{transfer_id}/intake` | `opsWorkshopIntake` | Ops/WM | Intake vehicle and open job card | Y |
| S4 | PATCH | `/v1/ops/workshop/job-cards/{job_card_id}` | `opsUpdateJobCard` | Ops/WM | Update tasks, parts, hold, promised ready time, QC | Y |
| S4 | POST | `/v1/ops/workshop/job-cards/{job_card_id}/schedule-delivery` | `opsScheduleDelivery` | Ops/WM | Schedule delivery assignment | Y |
| S4 | POST | `/v1/me/bookings/{booking_id}/payment-orders` | `meCreatePaymentOrder` | Customer | Create Razorpay order / payment link | Y |
| S4 | POST | `/v1/me/payment-orders/{order_id}/verify` | `meVerifyPayment` | Customer | Verify Razorpay checkout signature | Y |
| S4 | POST | `/v1/mechanic/bookings/{booking_id}/cash-collection` | `mechanicRecordCash` | Mechanic | Record cash collected (if enabled) | Y |
| S4 | POST | `/v1/ops/payments/{payment_id}/refund` | `opsRefundPayment` | Finance | Initiate refund | Y |
| S4 | GET | `/v1/me/bookings/{booking_id}/invoices` | `meListInvoices` | Customer | View itemized GST invoice & receipt | N |
| S4 | POST | `/v1/webhooks/razorpay` | `webhookRazorpayEvents` | Webhook | Signature-verified Razorpay webhook | N |
| S5 | GET | `/v1/me/vehicles/{vehicle_id}/history` | `meGetVehicleHistory` | Customer | Service history, inspections, parts, next due | N |
| S5 | GET | `/v1/me/warranties` | `meListWarranties` | Customer | Active & expired warranties | N |
| S5 | POST | `/v1/me/warranties/{warranty_id}/claims` | `meCreateWarrantyClaim` | Customer | Open warranty claim | Y |
| S5 | PATCH | `/v1/ops/warranty-claims/{claim_id}` | `opsReviewWarrantyClaim` | Ops/Support | Review & resolve warranty claim | Y |
| S5 | POST | `/v1/me/bookings/{booking_id}/feedback` | `meSubmitFeedback` | Customer | Submit rating & feedback | Y |
| S5 | POST | `/v1/me/support-tickets` | `meCreateSupportTicket` | Customer | Open support/dispute ticket | Y |
| S5 | GET | `/v1/ops/analytics/kpis` | `opsGetAnalyticsKpis` | Ops | Core KPIs (revenue, conversion, utilization, CSAT) | N |
