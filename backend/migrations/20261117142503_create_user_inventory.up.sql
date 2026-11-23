
CREATE TABLE user_inventory (
    id BIGSERIAL PRIMARY KEY,

    user_id BIGINT NOT NULL
        REFERENCES users(id)
        ON DELETE CASCADE,

    ingredient_id BIGINT NOT NULL
        REFERENCES ingredients(id)
        ON DELETE CASCADE,

    quantity DOUBLE PRECISION NOT NULL
        CHECK (quantity > 0),

    unit VARCHAR(50) NOT NULL,

    expiration_date TIMESTAMPTZ
);

CREATE INDEX user_inventory_user_expiration_idx
    ON user_inventory (user_id, expiration_date);
