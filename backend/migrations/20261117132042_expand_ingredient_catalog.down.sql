
BEGIN;

DROP TABLE IF EXISTS ingredient_aliases;

DROP INDEX IF EXISTS ingredients_category_id_idx;

ALTER TABLE ingredients
    DROP CONSTRAINT IF EXISTS ingredients_name_unique,
    DROP CONSTRAINT IF EXISTS ingredients_name_nonempty,
    DROP CONSTRAINT IF EXISTS ingredients_base_unit_nonempty,
    DROP CONSTRAINT IF EXISTS ingredients_category_fk,

    ALTER COLUMN category_id DROP NOT NULL,

    DROP COLUMN IF EXISTS calories_per_100g,
    DROP COLUMN IF EXISTS protein_per_100g,
    DROP COLUMN IF EXISTS fat_per_100g,
    DROP COLUMN IF EXISTS carbs_per_100g;

DROP TABLE IF EXISTS categories;

COMMIT;
