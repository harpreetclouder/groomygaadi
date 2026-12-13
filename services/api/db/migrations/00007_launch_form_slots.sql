-- +goose Up
-- Homepage launch bookings keep the chosen 90-minute window so it leaves the public calendar.
ALTER TABLE launch_booking_requests
    ADD COLUMN zone_id uuid REFERENCES zones(id) ON DELETE RESTRICT,
    ADD COLUMN slot_start timestamptz,
    ADD COLUMN slot_end timestamptz,
    ADD CONSTRAINT launch_booking_requests_slot_window
        CHECK (
            (slot_start IS NULL AND slot_end IS NULL)
            OR (slot_start IS NOT NULL AND slot_end IS NOT NULL AND slot_end > slot_start)
        );

CREATE UNIQUE INDEX launch_booking_requests_slot_idx
    ON launch_booking_requests (zone_id, slot_start)
    WHERE slot_start IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS launch_booking_requests_slot_idx;
ALTER TABLE launch_booking_requests
    DROP CONSTRAINT IF EXISTS launch_booking_requests_slot_window,
    DROP COLUMN IF EXISTS slot_end,
    DROP COLUMN IF EXISTS slot_start,
    DROP COLUMN IF EXISTS zone_id;
