# GroomyGaadi — Production Release Checklist (South Bangalore MVP)

Every item needs an owner sign-off and evidence (link/command output). Unchecked = not launch-ready.

## Business approvals (PRODUCT_REQUIREMENTS §5)
- [ ] B1 Domain(s) + DNS + TLS configured
- [ ] B2 Prices, labour rates, parts approved; all `is_draft_business_data` rows reviewed
- [ ] B3 Warranty policy + exclusions approved (legal)
- [ ] B4 Cancellation / reschedule policy approved
- [ ] B5 GST details configured; invoice sample approved by accountant
- [ ] B6 Zones, pincodes, geofences, travel charges verified on the ground
- [ ] B7 Working hours, slot rules, holidays configured
- [ ] B11 Privacy policy, terms, consent texts — legal review (DPDP)
- [ ] B12 Real brand photography/logo replace interim AI imagery

## Provider verification (ADR-012) — real credentials, real messages
- [ ] MSG91: DLT entity, sender ID, OTP + transactional templates approved; OTP delivered to a real phone
- [ ] Meta WhatsApp Cloud API: WABA verified, templates approved, delivery webhooks received
- [ ] Exotel: number provisioned, call flow tested, masked calling (if used) verified
- [ ] Razorpay: live keys, webhook secret, test + live payment, refund, payment link, duplicate webhook replay
- [ ] Google Maps: keys restricted by referrer/IP; geocode, autocomplete, ETA verified
- [ ] Object storage bucket private, CORS restricted, lifecycle rules set
- [ ] API refuses to start with sandbox adapters in production (verified)

## Engineering
- [ ] All 10 critical E2E journeys green (MASTER_BRIEF §14)
- [ ] 25 scenarios verified (docs/qa/SCENARIOS.md)
- [ ] Security review closed: no critical/high findings open
- [ ] Load test report meets NFRs
- [ ] Backups automated + restore drill performed
- [ ] Monitoring, alerting, log retention live; on-call contact defined
- [ ] Secrets in secret manager; none in git history
- [ ] Rollback procedure documented and rehearsed

## Operations
- [ ] Admin, dispatcher, workshop, support accounts created; onboarding guide followed
- [ ] Mechanics onboarded, documents verified, zones/skills set
- [ ] Support workflow & escalation contacts published
