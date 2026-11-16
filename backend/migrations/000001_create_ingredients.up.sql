BEGIN;

CREATE TABLE categories (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE CHECK (length(btrim(name)) > 0)
);

CREATE TABLE ingredients (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE CHECK (length(btrim(name)) > 0),
    category_id BIGINT NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    base_unit TEXT NOT NULL CHECK (length(btrim(base_unit)) > 0),
    calories_per_100g DOUBLE PRECISION NOT NULL CHECK (calories_per_100g >= 0 AND calories_per_100g < 'Infinity'::DOUBLE PRECISION),
    protein_per_100g DOUBLE PRECISION NOT NULL CHECK (protein_per_100g >= 0 AND protein_per_100g < 'Infinity'::DOUBLE PRECISION),
    fat_per_100g DOUBLE PRECISION NOT NULL CHECK (fat_per_100g >= 0 AND fat_per_100g < 'Infinity'::DOUBLE PRECISION),
    carbs_per_100g DOUBLE PRECISION NOT NULL CHECK (carbs_per_100g >= 0 AND carbs_per_100g < 'Infinity'::DOUBLE PRECISION)
);

CREATE INDEX ingredients_category_id_idx ON ingredients(category_id);

CREATE TABLE ingredient_aliases (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL CHECK (length(btrim(name)) > 0),
    ingredient_id BIGINT NOT NULL REFERENCES ingredients(id) ON DELETE CASCADE,
    UNIQUE (ingredient_id, name)
);

COMMIT;
