BEGIN;

CREATE TABLE recipe_imports (
    id BIGSERIAL PRIMARY KEY,

    provider TEXT NOT NULL
        CHECK (length(btrim(provider)) > 0),

    external_id TEXT NOT NULL
        CHECK (length(btrim(external_id)) > 0),

    title TEXT NOT NULL
        CHECK (length(btrim(title)) > 0),

    payload JSONB NOT NULL
        CHECK (jsonb_typeof(payload) = 'object'),

    status TEXT NOT NULL DEFAULT 'pending_review'
        CHECK (
            status IN (
                'pending_review',
                'rejected',
                'published'
            )
        ),

    recipe_id BIGINT
        REFERENCES recipes(id)
        ON DELETE SET NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (provider, external_id),

    CHECK (
        status <> 'published'
        OR recipe_id IS NOT NULL
    )
);

CREATE INDEX recipe_imports_status_idx
    ON recipe_imports(status);

COMMIT;