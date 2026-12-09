-- +goose Up
-- +goose StatementBegin
-- Sprint 1 seed. Every commercial value here is DRAFT business data (ADR-014, PRD §5 B2/B3/B5):
-- prices, GST SAC/HSN codes, warranty terms and segment classification must be approved before launch.
-- IDs are fixed so tests, docs and ops scripts can refer to them. Prefix: 01960000-0000-7000-8000-

INSERT INTO roles (code, description) VALUES
  ('CUSTOMER', 'Car owner using the customer web app'),
  ('MECHANIC', 'Verified field mechanic (mechanic app)'),
  ('DISPATCHER', 'Operations dispatcher'),
  ('WORKSHOP_MANAGER', 'Workshop manager'),
  ('SUPPORT_AGENT', 'Customer support agent'),
  ('FINANCE', 'Finance and reconciliation'),
  ('ADMIN', 'Administrator')
ON CONFLICT (code) DO NOTHING;

INSERT INTO tax_rates (id, code, description, code_kind, hsn_sac_code, rate_bp, effective_from, is_draft_business_data) VALUES
  ('01960000-0000-7000-8000-000000000801', 'GST_SERVICES_18', 'Motor vehicle maintenance and repair services (VERIFY SAC and rate with accountant)', 'SAC', '998719', 1800, '2026-01-01', true),
  ('01960000-0000-7000-8000-000000000802', 'GST_PARTS_28', 'Motor vehicle parts and accessories (VERIFY HSN and rate with accountant)', 'HSN', '8708', 2800, '2026-01-01', true);

INSERT INTO warranty_policies (id, code, name, terms_version, terms_text, duration_days, eligible_items, exclusions, is_active, is_draft_business_data) VALUES
  ('01960000-0000-7000-8000-000000000901', 'FULL_SERVICE_30D', 'One-month full-service warranty', 'DRAFT-1',
   'DRAFT terms pending legal review (PRD B3). Covers workmanship on services performed by GroomyGaadi for 30 days from payment.',
   30,
   '["Workmanship on services performed","Genuine parts fitted during the service"]',
   '["Wear items after 30 days","Damage from accidents, misuse or unauthorised repairs","Work performed by third-party workshops"]',
   true, true);

INSERT INTO service_categories (id, slug, name, description, sort_order, is_draft_business_data) VALUES
  ('01960000-0000-7000-8000-000000000101', 'periodic-servicing', 'Periodic servicing', 'Scheduled maintenance as per manufacturer interval', 10, true),
  ('01960000-0000-7000-8000-000000000102', 'general-inspection', 'General inspection', 'Multi-point health check of your car', 20, true),
  ('01960000-0000-7000-8000-000000000103', 'engine-oil-filter', 'Engine oil and filter', 'Oil and filter replacement', 30, true),
  ('01960000-0000-7000-8000-000000000104', 'battery', 'Battery', 'Battery inspection and replacement', 40, true),
  ('01960000-0000-7000-8000-000000000105', 'brakes', 'Brakes', 'Brake inspection and repair', 50, true),
  ('01960000-0000-7000-8000-000000000106', 'air-conditioning', 'Air conditioning', 'AC inspection and servicing', 60, true),
  ('01960000-0000-7000-8000-000000000107', 'wheels-tyres', 'Wheels and tyres', 'Wheel alignment, balancing and tyre services', 70, true),
  ('01960000-0000-7000-8000-000000000108', 'diagnostics-electrical', 'Diagnostics and electrical', 'Computer diagnostics and electrical faults', 80, true),
  ('01960000-0000-7000-8000-000000000109', 'breakdown-assistance', 'Breakdown assistance', 'Call-out help when your car will not start', 90, true),
  ('01960000-0000-7000-8000-000000000110', 'car-wash-detailing', 'Car wash and detailing', 'Exterior wash and interior cleaning at home', 100, true),
  ('01960000-0000-7000-8000-000000000111', 'minor-mechanical-repair', 'Minor mechanical repair', 'Eligible repairs done at your doorstep or in the workshop', 110, true),
  ('01960000-0000-7000-8000-000000000112', 'pre-purchase-inspection', 'Pre-purchase inspection', 'Independent check before you buy a used car', 120, true);

INSERT INTO services (id, category_id, slug, name, short_description, description, inclusions, faqs, parts_info,
  duration_minutes, doorstep_available, workshop_required, requires_inspection, starting_price_paise,
  warranty_policy_id, sort_order, is_active, is_draft_business_data) VALUES
  ('01960000-0000-7000-8000-000000000201', '01960000-0000-7000-8000-000000000101', 'basic-periodic-service', 'Basic periodic service',
   'Scheduled maintenance at your doorstep', 'Routine maintenance and fluid service as per the manufacturer interval.',
   '["Engine oil and filter change","Air filter check","Brake and fluid check","Battery health check","Fluid top-up"]',
   '[{"q":"Do I need to be at home?","a":"Be at the address or share a contact who can hand over the keys."}]',
   'Engine oil and filter are billed at the approved rate card.', 150, true, false, false, 149900,
   '01960000-0000-7000-8000-000000000901', 10, true, true),
  ('01960000-0000-7000-8000-000000000202', '01960000-0000-7000-8000-000000000101', 'full-periodic-service', 'Full periodic service',
   'Complete scheduled service with 30-day warranty', 'Comprehensive periodic service with a documented health report.',
   '["Everything in basic service","Spark plug check","Coolant and brake fluid service","Wheel and tyre inspection","Digital service report"]',
   '[{"q":"Is the warranty included?","a":"Yes, full-service packages include a one-month warranty on the work performed, subject to the terms."}]',
   'Parts used are listed on the invoice with their warranty period.', 240, true, false, false, 249900,
   '01960000-0000-7000-8000-000000000901', 20, true, true),
  ('01960000-0000-7000-8000-000000000203', '01960000-0000-7000-8000-000000000102', 'multipoint-inspection', 'Multi-point inspection',
   'Thirty-point check with photos', 'Inspection of engine, brakes, suspension, lights and electricals with photo evidence.',
   '["Engine and leak check","Brake pad and disc check","Suspension check","Lights and electricals","Photo report"]',
   '[{"q":"Will I get a report?","a":"Yes. Every finding is photographed and shared with you."}]',
   'No parts included.', 60, true, false, false, 49900, NULL, 30, true, true),
  ('01960000-0000-7000-8000-000000000204', '01960000-0000-7000-8000-000000000103', 'oil-filter-change', 'Engine oil and filter change',
   'Engine oil and filter replaced at home', 'Drain, replace oil and filter, and reset the service indicator.',
   '["Engine oil replacement","Oil filter replacement","Service indicator reset"]',
   '[{"q":"Which oil is used?","a":"Grade as per your manufacturer manual. Oil brand choice is shown before you confirm."}]',
   'Engine oil and oil filter are billed separately from labour.', 60, true, false, false, 129900, NULL, 40, true, true),
  ('01960000-0000-7000-8000-000000000205', '01960000-0000-7000-8000-000000000104', 'battery-test-fit', 'Battery test and fitment',
   'Battery health test, replacement if needed', 'Load test first, then replacement only with your approval.',
   '["Battery load test","Terminal cleaning","Fitment labour"]',
   '[{"q":"Will you replace the battery without asking?","a":"No. Replacement is quoted and needs your approval."}]',
   'Battery priced separately after the test.', 30, true, false, true, 49900, NULL, 50, true, true),
  ('01960000-0000-7000-8000-000000000206', '01960000-0000-7000-8000-000000000105', 'brake-inspection', 'Brake inspection',
   'Pads, discs and fluid check', 'Inspection of brake pads, discs, drums and fluid level with photo evidence.',
   '["Pad and disc measurement","Brake fluid check","Handbrake check"]',
   '[{"q":"Is brake repair included?","a":"No. Any required repair is quoted separately for your approval."}]',
   'Parts quoted separately.', 45, true, false, false, 39900, NULL, 60, true, true),
  ('01960000-0000-7000-8000-000000000207', '01960000-0000-7000-8000-000000000106', 'ac-service', 'AC service and gas check',
   'Cooling check, filter and gas level', 'Cabin filter, cooling performance check and refrigerant level check.',
   '["Cabin filter check","Cooling performance test","Refrigerant level check"]',
   '[{"q":"Is gas refilling included?","a":"Refill is quoted separately after the check."}]',
   'Cabin filter and refrigerant billed separately.', 90, true, false, false, 99900, NULL, 70, true, true),
  ('01960000-0000-7000-8000-000000000208', '01960000-0000-7000-8000-000000000107', 'wheel-alignment-balancing', 'Wheel alignment and balancing',
   'Alignment and balancing at your doorstep', 'Four-wheel alignment and balancing with a before and after report.',
   '["Four-wheel alignment","Wheel balancing","Before and after report"]',
   '[{"q":"Do you need the car to be lifted?","a":"Our mobile unit works on level ground without a lift."}]',
   'Weights and balancing consumables billed separately.', 60, true, false, false, 79900, NULL, 80, true, true),
  ('01960000-0000-7000-8000-000000000209', '01960000-0000-7000-8000-000000000108', 'computer-diagnostics', 'Computer diagnostics scan',
   'Fault code scan and explanation', 'Reads stored fault codes and explains them in plain language.',
   '["Full ECU fault code scan","Plain-language report"]',
   '[{"q":"Does the scan fix the fault?","a":"No. The scan identifies faults; any repair is quoted separately."}]',
   'No parts included.', 45, true, false, false, 49900, NULL, 90, true, true),
  ('01960000-0000-7000-8000-000000000210', '01960000-0000-7000-8000-000000000109', 'breakdown-callout', 'Breakdown assistance call-out',
   'Mechanic visits to diagnose a no-start', 'Mechanic attends to diagnose and attempt a roadside fix.',
   '["Mechanic call-out","Diagnosis on site"]',
   '[{"q":"Is towing included?","a":"Towing is not included in the call-out fee."}]',
   'Parts quoted separately.', 60, true, false, false, 99900, NULL, 100, true, true),
  ('01960000-0000-7000-8000-000000000211', '01960000-0000-7000-8000-000000000110', 'exterior-wash-interior-clean', 'Exterior wash and interior clean',
   'Waterless wash and vacuum at your doorstep', 'Exterior wash, interior vacuum and dashboard wipe-down.',
   '["Exterior wash","Interior vacuum","Dashboard wipe-down"]',
   '[{"q":"Do you need water?","a":"We use a waterless process where possible."}]',
   'Cleaning products are included.', 90, true, false, false, 59900, NULL, 110, true, true),
  ('01960000-0000-7000-8000-000000000212', '01960000-0000-7000-8000-000000000111', 'minor-repair-labour', 'Minor mechanical repair',
   'Eligible minor repairs at your doorstep', 'Minor repairs that can be completed at the customer location. Quoted after inspection.',
   '["Inspection","Labour for eligible minor repairs"]',
   '[{"q":"What is eligible?","a":"Repairs that can be done safely at home. Anything else is moved to the workshop with your approval."}]',
   'Parts priced after inspection.', 120, true, false, true, 49900, NULL, 120, true, true),
  ('01960000-0000-7000-8000-000000000213', '01960000-0000-7000-8000-000000000111', 'major-repair-diagnosis', 'Major repair diagnosis (workshop)',
   'Workshop diagnosis, then approved repair', 'The car is collected, diagnosed at our workshop and repaired only after your approval.',
   '["Pickup and delivery","Workshop diagnosis","Repair estimate for approval"]',
   '[{"q":"Will you start repairs without approval?","a":"No. The repair estimate needs your approval first."}]',
   'Repair parts and labour are quoted in the estimate.', 240, false, true, true, 99900, NULL, 130, true, true),
  ('01960000-0000-7000-8000-000000000214', '01960000-0000-7000-8000-000000000112', 'pre-purchase-report', 'Pre-purchase inspection report',
   'Independent report before you buy', 'Detailed inspection and written report for a used car you are considering.',
   '["Full inspection","Test drive","Written report with photos"]',
   '[{"q":"Can you inspect at the seller location?","a":"Yes, where the seller agrees and the location is in our service area."}]',
   'No parts included.', 90, true, false, false, 149900, NULL, 140, true, true);

INSERT INTO price_rules (id, service_id, segment, line_kind, label, amount_paise, tax_rate_id, effective_from, is_draft_business_data)
SELECT
  ('01960000-0000-7000-8000-0000000003' || lpad(to_hex(row_number() OVER (ORDER BY s.sort_order)), 2, '0'))::uuid,
  s.id, NULL, 'LABOUR', 'Service charge', s.starting_price_paise,
  '01960000-0000-7000-8000-000000000801', '2026-01-01', true
FROM services s;

INSERT INTO price_rules (id, service_id, segment, line_kind, label, amount_paise, tax_rate_id, effective_from, is_draft_business_data) VALUES
  ('01960000-0000-7000-8000-000000000351', '01960000-0000-7000-8000-000000000201', 'SUV', 'LABOUR', 'Service charge', 169900, '01960000-0000-7000-8000-000000000801', '2026-01-01', true),
  ('01960000-0000-7000-8000-000000000352', '01960000-0000-7000-8000-000000000202', 'SUV', 'LABOUR', 'Service charge', 279900, '01960000-0000-7000-8000-000000000801', '2026-01-01', true);

INSERT INTO vehicle_makes (id, name, slug, is_draft_business_data) VALUES
  ('01960000-0000-7000-8000-000000000401', 'Maruti Suzuki', 'maruti-suzuki', true),
  ('01960000-0000-7000-8000-000000000402', 'Hyundai', 'hyundai', true),
  ('01960000-0000-7000-8000-000000000403', 'Tata Motors', 'tata-motors', true),
  ('01960000-0000-7000-8000-000000000404', 'Honda', 'honda', true),
  ('01960000-0000-7000-8000-000000000405', 'Toyota', 'toyota', true),
  ('01960000-0000-7000-8000-000000000406', 'Mahindra', 'mahindra', true),
  ('01960000-0000-7000-8000-000000000407', 'Kia', 'kia', true);

INSERT INTO vehicle_models (id, make_id, name, slug, segment, is_draft_business_data) VALUES
  ('01960000-0000-7000-8000-000000000501', '01960000-0000-7000-8000-000000000401', 'Swift', 'swift', 'HATCHBACK', true),
  ('01960000-0000-7000-8000-000000000502', '01960000-0000-7000-8000-000000000401', 'Baleno', 'baleno', 'HATCHBACK', true),
  ('01960000-0000-7000-8000-000000000503', '01960000-0000-7000-8000-000000000401', 'Dzire', 'dzire', 'SEDAN', true),
  ('01960000-0000-7000-8000-000000000504', '01960000-0000-7000-8000-000000000401', 'Brezza', 'brezza', 'SUV', true),
  ('01960000-0000-7000-8000-000000000505', '01960000-0000-7000-8000-000000000402', 'i20', 'i20', 'HATCHBACK', true),
  ('01960000-0000-7000-8000-000000000506', '01960000-0000-7000-8000-000000000402', 'Verna', 'verna', 'SEDAN', true),
  ('01960000-0000-7000-8000-000000000507', '01960000-0000-7000-8000-000000000402', 'Creta', 'creta', 'SUV', true),
  ('01960000-0000-7000-8000-000000000508', '01960000-0000-7000-8000-000000000403', 'Tiago', 'tiago', 'HATCHBACK', true),
  ('01960000-0000-7000-8000-000000000509', '01960000-0000-7000-8000-000000000403', 'Nexon', 'nexon', 'SUV', true),
  ('01960000-0000-7000-8000-000000000510', '01960000-0000-7000-8000-000000000404', 'City', 'city', 'SEDAN', true),
  ('01960000-0000-7000-8000-000000000511', '01960000-0000-7000-8000-000000000404', 'Amaze', 'amaze', 'SEDAN', true),
  ('01960000-0000-7000-8000-000000000512', '01960000-0000-7000-8000-000000000405', 'Innova Crysta', 'innova-crysta', 'MUV', true),
  ('01960000-0000-7000-8000-000000000513', '01960000-0000-7000-8000-000000000405', 'Fortuner', 'fortuner', 'SUV', true),
  ('01960000-0000-7000-8000-000000000514', '01960000-0000-7000-8000-000000000406', 'Scorpio-N', 'scorpio-n', 'SUV', true),
  ('01960000-0000-7000-8000-000000000515', '01960000-0000-7000-8000-000000000407', 'Seltos', 'seltos', 'SUV', true);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1; -- seed rows are removed by restoring the database; ledger rows are never deleted in production
-- +goose StatementEnd
