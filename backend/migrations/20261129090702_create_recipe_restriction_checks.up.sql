BEGIN;

CREATE TABLE recipe_restriction_checks (
    recipe_id BIGINT NOT NULL
        REFERENCES recipes(id)
        ON DELETE CASCADE,

    restriction_type TEXT NOT NULL
        CHECK (
            restriction_type IN (
                'allergy',
                'diet',
                'dislike'
            )
        ),

    restriction_value TEXT NOT NULL
        CHECK (
            length(btrim(restriction_value)) > 0
            AND restriction_value =
                lower(btrim(restriction_value))
        ),

    is_compatible BOOLEAN NOT NULL,

    review_notes TEXT NOT NULL
        CHECK (length(btrim(review_notes)) > 0),

    reviewed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (
        recipe_id,
        restriction_type,
        restriction_value
    )
);

CREATE INDEX recipe_restriction_checks_lookup_idx
    ON recipe_restriction_checks (
        restriction_type,
        restriction_value,
        recipe_id
    );

COMMIT;