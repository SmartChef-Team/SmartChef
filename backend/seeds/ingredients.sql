-- Демонстрационные данные для локальной разработки, не часть миграции.
-- Повторный запуск сохраняет существующие записи без изменений.
BEGIN;

INSERT INTO categories (name)
VALUES ('Овощи'), ('Фрукты'), ('Молочные продукты')
ON CONFLICT (name) DO NOTHING;

INSERT INTO ingredients (
    name, category_id, base_unit,
    calories_per_100g, protein_per_100g, fat_per_100g, carbs_per_100g
)
SELECT seed.name, categories.id, seed.base_unit,
       seed.calories, seed.protein, seed.fat, seed.carbs
FROM (VALUES
    ('Помидор', 'Овощи', 'g', 18, 0.9, 0.2, 3.9),
    ('Огурец', 'Овощи', 'g', 15, 0.7, 0.1, 3.6),
    ('Яблоко', 'Фрукты', 'g', 52, 0.3, 0.2, 13.8)
) AS seed(name, category_name, base_unit, calories, protein, fat, carbs)
JOIN categories ON categories.name = seed.category_name
ON CONFLICT (name) DO NOTHING;

INSERT INTO ingredient_aliases (name, ingredient_id)
SELECT 'Томат', id FROM ingredients WHERE name = 'Помидор'
ON CONFLICT (ingredient_id, name) DO NOTHING;

COMMIT;
