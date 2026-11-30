-- Локальные демонстрационные рецепты SmartChef.
-- Файл не является миграцией.
-- Повторный запуск не создаёт дубликаты рецептов.

BEGIN;

DO $$
DECLARE
    tomato_id BIGINT;
    cucumber_id BIGINT;
    apple_id BIGINT;
    current_recipe_id BIGINT;
BEGIN
    -- Находим существующие ингредиенты.
    SELECT id INTO tomato_id
    FROM ingredients
    WHERE name = 'Помидор' AND base_unit = 'g';

    SELECT id INTO cucumber_id
    FROM ingredients
    WHERE name = 'Огурец' AND base_unit = 'g';

    SELECT id INTO apple_id
    FROM ingredients
    WHERE name = 'Яблоко' AND base_unit = 'g';

    -- Не создаём неполные рецепты.
    IF tomato_id IS NULL
       OR cucumber_id IS NULL
       OR apple_id IS NULL THEN

        RAISE EXCEPTION
            'Не найдены необходимые ингредиенты. '
            'Сначала выполните backend/seeds/ingredients.sql';
    END IF;

    -- ==========================================
    -- РЕЦЕПТ 1. Салат из помидоров и огурцов
    -- ==========================================

    SELECT recipe_id INTO current_recipe_id
    FROM recipe_sources
    WHERE provider = 'internal_demo'
      AND external_id = 'vegetable_salad_v1';

    IF current_recipe_id IS NULL THEN
        INSERT INTO recipes (
            title,
            description,
            cooking_time_minutes,
            base_portions,
            is_generated,
            review_status
        )
        VALUES (
            'Салат из помидоров и огурцов',
            'Простой овощной салат без заправки',
            10,
            2,
            FALSE,
            'approved'
        )
        RETURNING id INTO current_recipe_id;

        INSERT INTO recipe_sources (
            recipe_id,
            provider,
            external_id,
            license
        )
        VALUES (
            current_recipe_id,
            'internal_demo',
            'vegetable_salad_v1',
            'SmartChef original demo'
        );
    END IF;

    INSERT INTO recipe_ingredients (
        recipe_id,
        ingredient_id,
        quantity,
        unit
    )
    VALUES
        (current_recipe_id, tomato_id, 200, 'g'),
        (current_recipe_id, cucumber_id, 200, 'g')
    ON CONFLICT (recipe_id, ingredient_id)
    DO NOTHING;

    INSERT INTO recipe_steps (
        recipe_id,
        step_number,
        text
    )
    VALUES
        (current_recipe_id, 1, 'Помойте овощи.'),
        (current_recipe_id, 2, 'Нарежьте помидоры и огурцы.'),
        (current_recipe_id, 3, 'Смешайте овощи в миске.')
    ON CONFLICT (recipe_id, step_number)
    DO NOTHING;

    INSERT INTO recipe_meal_types (
        recipe_id,
        meal_type
    )
    VALUES
        (current_recipe_id, 'lunch'),
        (current_recipe_id, 'dinner')
    ON CONFLICT DO NOTHING;

    -- ==========================================
    -- РЕЦЕПТ 2. Огуречная нарезка
    -- ==========================================

    current_recipe_id := NULL;

    SELECT recipe_id INTO current_recipe_id
    FROM recipe_sources
    WHERE provider = 'internal_demo'
      AND external_id = 'cucumber_slices_v1';

    IF current_recipe_id IS NULL THEN
        INSERT INTO recipes (
            title,
            description,
            cooking_time_minutes,
            base_portions,
            is_generated,
            review_status
        )
        VALUES (
            'Огуречная нарезка',
            'Свежие огурцы, нарезанные для подачи',
            5,
            1,
            FALSE,
            'approved'
        )
        RETURNING id INTO current_recipe_id;

        INSERT INTO recipe_sources (
            recipe_id,
            provider,
            external_id,
            license
        )
        VALUES (
            current_recipe_id,
            'internal_demo',
            'cucumber_slices_v1',
            'SmartChef original demo'
        );
    END IF;

    INSERT INTO recipe_ingredients (
        recipe_id,
        ingredient_id,
        quantity,
        unit
    )
    VALUES (
        current_recipe_id,
        cucumber_id,
        180,
        'g'
    )
    ON CONFLICT (recipe_id, ingredient_id)
    DO NOTHING;

    INSERT INTO recipe_steps (
        recipe_id,
        step_number,
        text
    )
    VALUES
        (current_recipe_id, 1, 'Вымойте огурец.'),
        (current_recipe_id, 2, 'Нарежьте его тонкими ломтиками.')
    ON CONFLICT (recipe_id, step_number)
    DO NOTHING;

    INSERT INTO recipe_meal_types (
        recipe_id,
        meal_type
    )
    VALUES (
        current_recipe_id,
        'snack'
    )
    ON CONFLICT DO NOTHING;

    -- ==========================================
    -- РЕЦЕПТ 3. Яблочные дольки
    -- ==========================================

    current_recipe_id := NULL;

    SELECT recipe_id INTO current_recipe_id
    FROM recipe_sources
    WHERE provider = 'internal_demo'
      AND external_id = 'apple_slices_v1';

    IF current_recipe_id IS NULL THEN
        INSERT INTO recipes (
            title,
            description,
            cooking_time_minutes,
            base_portions,
            is_generated,
            review_status
        )
        VALUES (
            'Яблочные дольки',
            'Свежие яблоки для лёгкого перекуса',
            5,
            1,
            FALSE,
            'approved'
        )
        RETURNING id INTO current_recipe_id;

        INSERT INTO recipe_sources (
            recipe_id,
            provider,
            external_id,
            license
        )
        VALUES (
            current_recipe_id,
            'internal_demo',
            'apple_slices_v1',
            'SmartChef original demo'
        );
    END IF;

    INSERT INTO recipe_ingredients (
        recipe_id,
        ingredient_id,
        quantity,
        unit
    )
    VALUES (
        current_recipe_id,
        apple_id,
        180,
        'g'
    )
    ON CONFLICT (recipe_id, ingredient_id)
    DO NOTHING;

    INSERT INTO recipe_steps (
        recipe_id,
        step_number,
        text
    )
    VALUES
        (current_recipe_id, 1, 'Вымойте яблоко.'),
        (current_recipe_id, 2, 'Удалите сердцевину.'),
        (current_recipe_id, 3, 'Нарежьте яблоко дольками.')
    ON CONFLICT (recipe_id, step_number)
    DO NOTHING;

    INSERT INTO recipe_meal_types (
        recipe_id,
        meal_type
    )
    VALUES
        (current_recipe_id, 'breakfast'),
        (current_recipe_id, 'snack')
    ON CONFLICT DO NOTHING;
END
$$;

COMMIT;