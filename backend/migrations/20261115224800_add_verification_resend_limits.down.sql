DROP TABLE IF EXISTS email_verification_issuances;

ALTER TABLE email_verification_tokens
    DROP CONSTRAINT email_verification_hourly_attempts_check;

ALTER TABLE email_verification_tokens
    DROP COLUMN failed_attempts_in_window,
    DROP COLUMN failed_attempts_window_started_at;