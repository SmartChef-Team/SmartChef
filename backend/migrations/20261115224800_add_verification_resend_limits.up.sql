ALTER TABLE email_verification_tokens
    ADD COLUMN failed_attempts_in_window INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN failed_attempts_window_started_at TIMESTAMPTZ;

UPDATE email_verification_tokens
SET failed_attempts_window_started_at = created_at;

ALTER TABLE email_verification_tokens
    ALTER COLUMN failed_attempts_window_started_at SET NOT NULL;

ALTER TABLE email_verification_tokens
    ALTER COLUMN failed_attempts_window_started_at SET DEFAULT NOW();    

ALTER TABLE email_verification_tokens
    ADD CONSTRAINT email_verification_hourly_attempts_check
    CHECK (failed_attempts_in_window BETWEEN 0 AND 10);

CREATE TABLE email_verification_issuances (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX email_verification_issuances_user_time_idx
    ON email_verification_issuances (user_id, issued_at DESC);

INSERT INTO email_verification_issuances (user_id, issued_at)
SELECT user_id, created_at
FROM email_verification_tokens;