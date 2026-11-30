BEGIN;

DO $$
DECLARE
    v_tomato_id BIGINT;
    v_cucumber_id BIGINT;
    v_apple_id BIGINT;

    v_recipe_id BIGINT;
    item RECORD;

BEGIN
    -- ==========================================
    -- 1. Получаем ID ингредиентов
    -- ==========================================

    SELECT id
    INTO v_tomato_id
    FROM ingredients
    WHERE lower(btrim(name)) = 'помидор';

    SELECT id
    INTO v_cucumber_id
    FROM ingredients
    WHERE lower(btrim(name)) = 'огурец';

    SELECT id
    INTO v_apple_id
    FROM ingredients
    WHERE lower(btrim(name)) = 'яблоко';

    -- Проверяем наличие обязательных продуктов.
    IF v_tomato_id IS NULL
       OR v_cucumber_id IS NULL
       OR v_apple_id IS NULL
    THEN
        RAISE EXCEPTION
            'Не найдены обязательные ингредиенты MVP';
    END IF;

    -- ==========================================
    -- 2. Создаём тестовые рецепты
    -- ==========================================

    FOR item IN
        SELECT *
        FROM (
            VALUES
                (
                    'vegetable_salad_v1',
                    'Салат из помидоров и огурцов',
                    'Простой салат из свежих овощей',
                    10,
                    2
                ),
                (
                    'cucumber_slices_v1',
                    'Огуречная нарезка',
                    'Свежие огурцы, нарезанные ломтиками',
                    5,
                    1
                ),
                (
                    'apple_slices_v1',
                    'Яблочные дольки',
                    'Свежее яблоко, нарезанное дольками',
                    5,
                    1
                )
        ) AS recipes_data(
            external_id,
            title,
            description,
            minutes,
            portions
        )

    LOOP
        v_recipe_id := NULL;

        -- Проверяем, существует ли рецепт.
        SELECT rs.recipe_id
        INTO v_recipe_id
        FROM recipe_sources rs
        WHERE rs.provider = 'internal_demo'
          AND rs.external_id = item.external_id;

        -- Если рецепта ещё нет, создаём его.
        IF v_recipe_id IS NULL THEN

            INSERT INTO recipes (
                title,
                description,
                cooking_time_minutes,
                base_portions,
                image_url,
                is_generated,
                review_status
            )
            VALUES (
                item.title,
                item.description,
                item.minutes,
                item.portions,
                '',
                FALSE,
                'approved'
            )
            RETURNING id INTO v_recipe_id;

            -- Сохраняем источник рецепта.
            INSERT INTO recipe_sources (
                recipe_id,
                provider,
                external_id,
                source_url,
                license
            )
            VALUES (
                v_recipe_id,
                'internal_demo',
                item.external_id,
                'internal://smartchef/mvp/' || item.external_id,
                'internal_demo'
            );

        END IF;

        -- ======================================
        -- 3. Салат из помидоров и огурцов
        -- ======================================

        IF item.external_id = 'vegetable_salad_v1' THEN

            -- Ингредиенты.
            INSERT INTO recipe_ingredients (
                recipe_id,
                ingredient_id,
                quantity,
                unit
            )
            VALUES
                (
                    v_recipe_id,
                    v_tomato_id,
                    200,
                    'g'
                ),
                (
                    v_recipe_id,
                    v_cucumber_id,
                    200,
                    'g'
                )
            ON CONFLICT (recipe_id, ingredient_id)
            DO NOTHING;

            -- Шаги приготовления.
            INSERT INTO recipe_steps (
                recipe_id,
                step_number,
                text
            )
            VALUES
                (
                    v_recipe_id,
                    1,
                    'Вымыть помидоры и огурцы.'
                ),
                (
                    v_recipe_id,
                    2,
                    'Нарезать овощи.'
                ),
                (
                    v_recipe_id,
                    3,
                    'Соединить овощи и перемешать.'
                )
            ON CONFLICT (recipe_id, step_number)
            DO NOTHING;

            -- Типы приёмов пищи.
            INSERT INTO recipe_meal_types (
                recipe_id,
                meal_type
            )
            VALUES
                (
                    v_recipe_id,
                    'lunch'
                ),
                (
                    v_recipe_id,
                    'dinner'
                )
            ON CONFLICT DO NOTHING;

        -- ======================================
        -- 4. Огуречная нарезка
        -- ======================================

        ELSIF item.external_id = 'cucumber_slices_v1' THEN

            -- Ингредиенты.
            INSERT INTO recipe_ingredients (
                recipe_id,
                ingredient_id,
                quantity,
                unit
            )
            VALUES
                (
                    v_recipe_id,
                    v_cucumber_id,
                    180,
                    'g'
                )
            ON CONFLICT (recipe_id, ingredient_id)
            DO NOTHING;

            -- Шаги приготовления.
            INSERT INTO recipe_steps (
                recipe_id,
                step_number,
                text
            )
            VALUES
                (
                    v_recipe_id,
                    1,
                    'Вымыть огурец.'
                ),
                (
                    v_recipe_id,
                    2,
                    'Нарезать тонкими ломтиками.'
                )
            ON CONFLICT (recipe_id, step_number)
            DO NOTHING;

            -- Тип приёма пищи.
            INSERT INTO recipe_meal_types (
                recipe_id,
                meal_type
            )
            VALUES
                (
                    v_recipe_id,
                    'snack'
                )
            ON CONFLICT DO NOTHING;

        -- ======================================
        -- 5. Яблочные дольки
        -- ======================================

        ELSIF item.external_id = 'apple_slices_v1' THEN

            -- Ингредиенты.
            INSERT INTO recipe_ingredients (
                recipe_id,
                ingredient_id,
                quantity,
                unit
            )
            VALUES
                (
                    v_recipe_id,
                    v_apple_id,
                    180,
                    'g'
                )
            ON CONFLICT (recipe_id, ingredient_id)
            DO NOTHING;

            -- Шаги приготовления.
            INSERT INTO recipe_steps (
                recipe_id,
                step_number,
                text
            )
            VALUES
                (
                    v_recipe_id,
                    1,
                    'Вымыть яблоко.'
                ),
                (
                    v_recipe_id,
                    2,
                    'Удалить сердцевину.'
                ),
                (
                    v_recipe_id,
                    3,
                    'Нарезать яблоко дольками.'
                )
            ON CONFLICT (recipe_id, step_number)
            DO NOTHING;

            -- Типы приёмов пищи.
            INSERT INTO recipe_meal_types (
                recipe_id,
                meal_type
            )
            VALUES
                (
                    v_recipe_id,
                    'breakfast'
                ),
                (
                    v_recipe_id,
                    'snack'
                )
            ON CONFLICT DO NOTHING;

        END IF;

    END LOOP;

END $$;

COMMIT;