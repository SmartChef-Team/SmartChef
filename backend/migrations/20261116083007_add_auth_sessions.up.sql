CREATE TABLE auth_sessions (
    id VARCHAR(32) PRIMARY KEY,
    user_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    refresh_token_hash BYTEA NOT NULL UNIQUE,
    previous_refresh_token_hash BYTEA,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    rotated_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,

    CONSTRAINT auth_session_expiration_check
        CHECK (expires_at > created_at),

    CONSTRAINT auth_session_hash_length_check
        CHECK (OCTET_LENGTH(refresh_token_hash) = 32),

    CONSTRAINT auth_session_previous_hash_length_check
        CHECK (
            previous_refresh_token_hash IS NULL
            OR OCTET_LENGTH(previous_refresh_token_hash) = 32
        )
);

CREATE INDEX auth_sessions_user_id_idx
    ON auth_sessions (user_id);

CREATE INDEX auth_sessions_expires_at_idx
    ON auth_sessions (expires_at);