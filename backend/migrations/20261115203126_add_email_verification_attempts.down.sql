ALTER TABLE email_verification_tokens
    DROP CONSTRAINT email_verification_failed_attempts_check;

ALTER TABLE email_verification_tokens
    DROP COLUMN failed_attempts;