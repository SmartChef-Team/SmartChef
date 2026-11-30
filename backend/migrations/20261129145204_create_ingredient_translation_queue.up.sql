BEGIN;

-- Черновик словаря внешних ингредиентов; существующий ingredients не меняется.
CREATE TABLE ingredient_translation_queue (
    provider TEXT NOT NULL DEFAULT 'themealdb',
    source_name TEXT NOT NULL,
    suggested_name TEXT,
    suggested_category TEXT,
    suggested_unit TEXT,
    target_ingredient_id BIGINT REFERENCES ingredients(id) ON DELETE RESTRICT,
    calories_per_100g NUMERIC(12,3),
    protein_per_100g NUMERIC(12,3),
    fat_per_100g NUMERIC(12,3),
    carbs_per_100g NUMERIC(12,3),
    review_notes TEXT NOT NULL DEFAULT '',
    reviewed BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(provider, source_name),
    CHECK (source_name = lower(btrim(source_name)) AND source_name <> ''),
    CHECK (suggested_unit IS NULL OR suggested_unit IN ('g','ml','pcs')),
    CHECK (calories_per_100g IS NULL OR calories_per_100g >= 0),
    CHECK (protein_per_100g IS NULL OR protein_per_100g >= 0),
    CHECK (fat_per_100g IS NULL OR fat_per_100g >= 0),
    CHECK (carbs_per_100g IS NULL OR carbs_per_100g >= 0),
    CHECK (
        NOT reviewed OR (
            suggested_name IS NOT NULL AND btrim(suggested_name) <> ''
            AND (
                target_ingredient_id IS NOT NULL OR (
                    suggested_category IS NOT NULL AND btrim(suggested_category) <> ''
                    AND suggested_unit IS NOT NULL
                    AND calories_per_100g IS NOT NULL
                    AND protein_per_100g IS NOT NULL
                    AND fat_per_100g IS NOT NULL
                    AND carbs_per_100g IS NOT NULL
                )
            )
        )
    )
);

COMMIT;
