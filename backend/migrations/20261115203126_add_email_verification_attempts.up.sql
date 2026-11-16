ALTER TABLE email_verification_tokens
    ADD COLUMN failed_attempts INTEGER NOT NULL DEFAULT 0;

ALTER TABLE email_verification_tokens
    ADD CONSTRAINT email_verification_failed_attempts_check
    CHECK (failed_attempts BETWEEN 0 AND 5);