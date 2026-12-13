-- +goose Up
-- Launch booking calendar: 10:00–21:00 IST daily, 90-minute windows, one booking per window.
UPDATE zone_slot_rules
SET open_local = '10:00',
    close_local = '21:00',
    slot_minutes = 90,
    capacity = 1,
    updated_at = now()
WHERE zone_id = '01960000-0000-7000-8000-000000000501';

UPDATE slot_capacity
SET capacity = 1,
    updated_at = now()
WHERE zone_id = '01960000-0000-7000-8000-000000000501'
  AND reserved <= 1;

-- +goose Down
UPDATE zone_slot_rules
SET open_local = CASE WHEN weekday = 0 THEN TIME '09:00' ELSE TIME '08:00' END,
    close_local = CASE WHEN weekday = 0 THEN TIME '18:00' ELSE TIME '19:00' END,
    slot_minutes = 60,
    capacity = CASE WHEN weekday = 0 THEN 3 ELSE 4 END,
    updated_at = now()
WHERE zone_id = '01960000-0000-7000-8000-000000000501';
