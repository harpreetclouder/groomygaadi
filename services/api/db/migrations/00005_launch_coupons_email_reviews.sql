-- +goose Up
-- Launch booking requests, ₹200 coupons, outbound email evidence, and review lookup indexes.

CREATE TABLE coupons (
    id                     uuid PRIMARY KEY,
    code                   text NOT NULL UNIQUE CHECK (code ~ '^GG200-[A-Z0-9]{6}$'),
    amount_paise           bigint NOT NULL CHECK (amount_paise > 0),
    phone_e164             text NOT NULL CHECK (phone_e164 ~ '^\+91[6-9][0-9]{9}$'),
    email                  citext NOT NULL CHECK (email ~ '^[^@\s]+@[^@\s]+\.[^@\s]+$'),
    source                 text NOT NULL CHECK (source IN ('LAUNCH_FORM')),
    status                 text NOT NULL DEFAULT 'ISSUED'
                           CHECK (status IN ('ISSUED','REDEEMED','EXPIRED','VOID')),
    expires_at             timestamptz NOT NULL,
    redeemed_booking_id    uuid REFERENCES bookings(id) ON DELETE RESTRICT,
    redeemed_at            timestamptz,
    created_at             timestamptz NOT NULL DEFAULT now(),
    CHECK (status <> 'REDEEMED' OR (redeemed_booking_id IS NOT NULL AND redeemed_at IS NOT NULL))
);
CREATE UNIQUE INDEX coupons_launch_phone_idx ON coupons (phone_e164) WHERE source = 'LAUNCH_FORM';
CREATE UNIQUE INDEX coupons_launch_email_idx ON coupons (email) WHERE source = 'LAUNCH_FORM';

CREATE TABLE launch_booking_requests (
    id                     uuid PRIMARY KEY,
    full_name              text NOT NULL CHECK (length(full_name) BETWEEN 1 AND 120),
    email                  citext NOT NULL CHECK (email ~ '^[^@\s]+@[^@\s]+\.[^@\s]+$'),
    phone_e164             text NOT NULL CHECK (phone_e164 ~ '^\+91[6-9][0-9]{9}$'),
    pincode                text CHECK (pincode IS NULL OR pincode ~ '^[0-9]{6}$'),
    service_id             uuid REFERENCES services(id) ON DELETE RESTRICT,
    coupon_id              uuid NOT NULL REFERENCES coupons(id) ON DELETE RESTRICT,
    consent_granted        boolean NOT NULL CHECK (consent_granted),
    consent_text_version   text NOT NULL,
    created_at             timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX launch_booking_requests_phone_idx ON launch_booking_requests (phone_e164);

CREATE TABLE outbound_emails (
    id                     uuid PRIMARY KEY,
    to_email               citext NOT NULL,
    template_key           text NOT NULL,
    subject                text NOT NULL,
    body                   text NOT NULL,
    provider               text NOT NULL,
    provider_message_id    text,
    status                 text NOT NULL
                           CHECK (status IN ('SENT','FAILED_PERMANENT','SKIPPED')),
    last_error             text,
    created_at             timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX outbound_emails_created_idx ON outbound_emails (created_at DESC);
CREATE INDEX booking_feedback_created_idx ON booking_feedback (created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS booking_feedback_created_idx;
DROP TABLE IF EXISTS outbound_emails;
DROP TABLE IF EXISTS launch_booking_requests;
DROP TABLE IF EXISTS coupons;
