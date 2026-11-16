
ALTER TABLE users
    ALTER COLUMN family_size SET NOT NULL;

DROP TABLE email_verification_tokens;

ALTER TABLE users
    DROP COLUMN email_verified_at;
