
BEGIN;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM ingredients LIMIT 1) THEN
        RAISE EXCEPTION
            'ingredients contains data; reviewed backfill is required';
    END IF;
END
$$;


CREATE TABLE categories (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    CONSTRAINT categories_name_nonempty
        CHECK (length(btrim(name)) > 0)
);


ALTER TABLE ingredients
    ALTER COLUMN category_id SET NOT NULL,

    ADD COLUMN calories_per_100g DOUBLE PRECISION NOT NULL
        CHECK (
            calories_per_100g >= 0
            AND calories_per_100g < 'Infinity'::DOUBLE PRECISION
        ),

    ADD COLUMN protein_per_100g DOUBLE PRECISION NOT NULL
        CHECK (
            protein_per_100g >= 0
            AND protein_per_100g < 'Infinity'::DOUBLE PRECISION
        ),

    ADD COLUMN fat_per_100g DOUBLE PRECISION NOT NULL
        CHECK (
            fat_per_100g >= 0
            AND fat_per_100g < 'Infinity'::DOUBLE PRECISION
        ),

    ADD COLUMN carbs_per_100g DOUBLE PRECISION NOT NULL
        CHECK (
            carbs_per_100g >= 0
            AND carbs_per_100g < 'Infinity'::DOUBLE PRECISION
        );


ALTER TABLE ingredients
    ADD CONSTRAINT ingredients_name_unique
        UNIQUE (name),

    ADD CONSTRAINT ingredients_name_nonempty
        CHECK (length(btrim(name)) > 0),

    ADD CONSTRAINT ingredients_base_unit_nonempty
        CHECK (length(btrim(base_unit)) > 0),

    ADD CONSTRAINT ingredients_category_fk
        FOREIGN KEY (category_id)
        REFERENCES categories(id)
        ON DELETE RESTRICT;

CREATE INDEX ingredients_category_id_idx
    ON ingredients(category_id);


CREATE TABLE ingredient_aliases (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL
        CHECK (length(btrim(name)) > 0),

    ingredient_id BIGINT NOT NULL
        REFERENCES ingredients(id)
        ON DELETE CASCADE,

    UNIQUE (ingredient_id, name)
);

COMMIT;
