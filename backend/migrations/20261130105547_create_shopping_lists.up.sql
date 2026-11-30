BEGIN;

CREATE TABLE shopping_lists (
    id BIGSERIAL PRIMARY KEY,

    user_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    menu_id BIGINT NOT NULL
        REFERENCES menus(id) ON DELETE CASCADE,

    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'completed')),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (user_id, menu_id)
);

CREATE INDEX shopping_lists_user_created_idx
    ON shopping_lists (user_id, created_at DESC);

CREATE TABLE shopping_list_items (
    id BIGSERIAL PRIMARY KEY,

    shopping_list_id BIGINT NOT NULL
        REFERENCES shopping_lists(id) ON DELETE CASCADE,

    ingredient_id BIGINT NOT NULL
        REFERENCES ingredients(id) ON DELETE RESTRICT,

    required_quantity NUMERIC(12,3) NOT NULL
        CHECK (required_quantity > 0),

    available_quantity NUMERIC(12,3) NOT NULL
        CHECK (available_quantity >= 0),

    quantity_to_buy NUMERIC(12,3) NOT NULL
        CHECK (quantity_to_buy > 0),

    unit VARCHAR(50) NOT NULL
        CHECK (length(btrim(unit)) > 0),

    is_bought BOOLEAN NOT NULL DEFAULT FALSE,

    UNIQUE (shopping_list_id, ingredient_id)
);

COMMIT;