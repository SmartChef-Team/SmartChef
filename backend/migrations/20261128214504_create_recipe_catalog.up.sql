BEGIN;

CREATE TABLE recipes (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL CHECK (length(btrim(title)) > 0),
    description TEXT NOT NULL DEFAULT '',
    cooking_time_minutes INTEGER NOT NULL CHECK (cooking_time_minutes > 0),
    base_portions INTEGER NOT NULL CHECK (base_portions > 0),
    image_url TEXT,
    is_generated BOOLEAN NOT NULL DEFAULT FALSE,
    review_status TEXT NOT NULL DEFAULT 'pending_review'
        CHECK (review_status IN ('pending_review', 'approved', 'rejected', 'archived')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX recipes_approved_time_idx
    ON recipes (cooking_time_minutes, id)
    WHERE review_status = 'approved';

CREATE TABLE recipe_steps (
    id BIGSERIAL PRIMARY KEY,
    recipe_id BIGINT NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
    step_number INTEGER NOT NULL CHECK (step_number > 0),
    text TEXT NOT NULL CHECK (length(btrim(text)) > 0),
    UNIQUE (recipe_id, step_number)
);

CREATE TABLE recipe_ingredients (
    id BIGSERIAL PRIMARY KEY,
    recipe_id BIGINT NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
    ingredient_id BIGINT NOT NULL REFERENCES ingredients(id) ON DELETE RESTRICT,
    quantity NUMERIC(12,3) NOT NULL CHECK (quantity > 0),
    unit VARCHAR(50) NOT NULL CHECK (length(btrim(unit)) > 0),
    UNIQUE (recipe_id, ingredient_id)
);

CREATE INDEX recipe_ingredients_ingredient_idx
    ON recipe_ingredients (ingredient_id, recipe_id);

CREATE TABLE recipe_sources (
    id BIGSERIAL PRIMARY KEY,
    recipe_id BIGINT NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
    provider TEXT NOT NULL CHECK (length(btrim(provider)) > 0),
    external_id TEXT CHECK (external_id IS NULL OR length(btrim(external_id)) > 0),
    source_url TEXT,
    license TEXT,
    imported_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (provider, external_id)
);

CREATE INDEX recipe_sources_recipe_id_idx ON recipe_sources (recipe_id);

CREATE TABLE recipe_meal_types (
    recipe_id BIGINT NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
    meal_type VARCHAR(20) NOT NULL
        CHECK (meal_type IN ('breakfast', 'lunch', 'dinner', 'snack')),
    PRIMARY KEY (recipe_id, meal_type)
);

COMMIT;
