BEGIN;

-- Сформированные меню пользователей.
CREATE TABLE menus (
    id BIGSERIAL PRIMARY KEY,

    user_id BIGINT NOT NULL
        REFERENCES users(id)
        ON DELETE CASCADE,

    requested_count INTEGER NOT NULL
        CHECK (requested_count BETWEEN 1 AND 10),

    status TEXT NOT NULL DEFAULT 'generated'
        CHECK (
            status IN (
                'generated',
                'confirmed',
                'cancelled'
            )
        ),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX menus_user_created_idx
    ON menus(user_id, created_at DESC);


-- Блюда, входящие в меню.
CREATE TABLE menu_items (
    id BIGSERIAL PRIMARY KEY,

    menu_id BIGINT NOT NULL
        REFERENCES menus(id)
        ON DELETE CASCADE,

    recipe_id BIGINT NOT NULL
        REFERENCES recipes(id)
        ON DELETE RESTRICT,

    position INTEGER NOT NULL
        CHECK (position > 0),

    servings INTEGER NOT NULL
        CHECK (servings > 0),

    inventory_coverage NUMERIC(5,4) NOT NULL DEFAULT 0
        CHECK (inventory_coverage BETWEEN 0 AND 1),

    UNIQUE (menu_id, position),
    UNIQUE (menu_id, recipe_id)
);

CREATE INDEX menu_items_recipe_id_idx
    ON menu_items(recipe_id);


-- Задания генерации.
-- Пока резервируем структуру под будущую
-- асинхронную генерацию и подключение ИИ.
CREATE TABLE menu_generation_jobs (
    id BIGSERIAL PRIMARY KEY,

    user_id BIGINT NOT NULL
        REFERENCES users(id)
        ON DELETE CASCADE,

    requested_count INTEGER NOT NULL
        CHECK (requested_count BETWEEN 1 AND 10),

    request_json JSONB NOT NULL DEFAULT '{}'::jsonb,

    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (
            status IN (
                'pending',
                'running',
                'done',
                'failed'
            )
        ),

    result_menu_id BIGINT
        REFERENCES menus(id)
        ON DELETE SET NULL,

    error_code TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX menu_generation_jobs_user_created_idx
    ON menu_generation_jobs(user_id, created_at DESC);

COMMIT;