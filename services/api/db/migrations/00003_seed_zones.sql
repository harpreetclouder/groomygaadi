-- +goose Up
-- Draft South Bangalore launch zone, pincodes, and weekly slot rules (S2-01 / S2-02).
-- Marked is_draft_business_data = true until owner confirms final launch boundaries.

INSERT INTO zones (id, code, name, center, radius_m, priority, travel_charge_paise, is_active, is_draft_business_data)
VALUES (
    '01960000-0000-7000-8000-000000000501',
    'BLR-SOUTH-01',
    'South Bangalore',
    ST_SetSRID(ST_MakePoint(77.6101, 12.9165), 4326)::geography,
    10000,
    10,
    0,
    true,
    true
) ON CONFLICT (id) DO NOTHING;

INSERT INTO zone_pincodes (zone_id, pincode) VALUES
    ('01960000-0000-7000-8000-000000000501', '560011'), -- Jayanagar
    ('01960000-0000-7000-8000-000000000501', '560034'), -- Koramangala
    ('01960000-0000-7000-8000-000000000501', '560070'), -- Banashankari
    ('01960000-0000-7000-8000-000000000501', '560076'), -- BTM Layout
    ('01960000-0000-7000-8000-000000000501', '560078'), -- JP Nagar
    ('01960000-0000-7000-8000-000000000501', '560100'), -- Electronic City
    ('01960000-0000-7000-8000-000000000501', '560102')  -- HSR Layout
ON CONFLICT DO NOTHING;

-- Weekly slot rules (0=Sun..6=Sat, IST): 08:00–19:00, 60-min slots, capacity 4, 120-min cutoff, 30-min buffer.
INSERT INTO zone_slot_rules (id, zone_id, weekday, open_local, close_local, slot_minutes, capacity, cutoff_minutes, buffer_minutes, is_active, is_draft_business_data)
VALUES
    ('01960000-0000-7000-8000-000000000600', '01960000-0000-7000-8000-000000000501', 0, '09:00', '18:00', 60, 3, 120, 30, true, true),
    ('01960000-0000-7000-8000-000000000601', '01960000-0000-7000-8000-000000000501', 1, '08:00', '19:00', 60, 4, 120, 30, true, true),
    ('01960000-0000-7000-8000-000000000602', '01960000-0000-7000-8000-000000000501', 2, '08:00', '19:00', 60, 4, 120, 30, true, true),
    ('01960000-0000-7000-8000-000000000603', '01960000-0000-7000-8000-000000000501', 3, '08:00', '19:00', 60, 4, 120, 30, true, true),
    ('01960000-0000-7000-8000-000000000604', '01960000-0000-7000-8000-000000000501', 4, '08:00', '19:00', 60, 4, 120, 30, true, true),
    ('01960000-0000-7000-8000-000000000605', '01960000-0000-7000-8000-000000000501', 5, '08:00', '19:00', 60, 4, 120, 30, true, true),
    ('01960000-0000-7000-8000-000000000606', '01960000-0000-7000-8000-000000000501', 6, '08:00', '19:00', 60, 4, 120, 30, true, true)
ON CONFLICT (zone_id, weekday) DO NOTHING;

-- +goose Down
DELETE FROM zone_slot_rules WHERE zone_id = '01960000-0000-7000-8000-000000000501';
DELETE FROM zone_pincodes WHERE zone_id = '01960000-0000-7000-8000-000000000501';
DELETE FROM zones WHERE id = '01960000-0000-7000-8000-000000000501';
