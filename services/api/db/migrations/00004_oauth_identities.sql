-- +goose Up
-- Customer Google and Apple sign-in. Phone remains the account key; this row links a provider subject to that user.

CREATE TABLE oauth_identities (
    id         uuid PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    provider   text NOT NULL CHECK (provider IN ('google', 'apple')),
    subject    text NOT NULL CHECK (length(subject) BETWEEN 1 AND 255),
    email      citext,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider, subject)
);
CREATE INDEX oauth_identities_user_idx ON oauth_identities (user_id);

-- +goose Down
DROP TABLE oauth_identities;
