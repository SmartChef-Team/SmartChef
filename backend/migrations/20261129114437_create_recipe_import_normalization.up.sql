BEGIN;

-- Подтверждённые соответствия между названиями
-- внешнего источника и ингредиентами SmartChef.
CREATE TABLE recipe_import_ingredient_aliases (
    provider TEXT NOT NULL,
    source_name TEXT NOT NULL,
    ingredient_id BIGINT NOT NULL
        REFERENCES ingredients(id) ON DELETE RESTRICT,

    PRIMARY KEY (provider, source_name),

    CHECK (
        source_name = lower(btrim(source_name))
        AND source_name <> ''
    )
);

-- Подготовленные ингредиенты импортированных рецептов.
CREATE TABLE recipe_import_ingredient_drafts (
    import_id BIGINT NOT NULL
        REFERENCES recipe_imports(id) ON DELETE CASCADE,

    position INTEGER NOT NULL
        CHECK (position BETWEEN 1 AND 20),

    source_name TEXT NOT NULL,
    source_measure TEXT NOT NULL DEFAULT '',

    ingredient_id BIGINT
        REFERENCES ingredients(id) ON DELETE RESTRICT,

    quantity NUMERIC(12,3)
        CHECK (quantity > 0),

    unit TEXT,

    verified BOOLEAN NOT NULL DEFAULT FALSE,

    PRIMARY KEY (import_id, position),

    CHECK (
        NOT verified
        OR (
            ingredient_id IS NOT NULL
            AND quantity IS NOT NULL
            AND unit IS NOT NULL
            AND btrim(unit) <> ''
        )
    )
);

CREATE INDEX recipe_import_drafts_ingredient_idx
    ON recipe_import_ingredient_drafts(ingredient_id);

COMMIT;