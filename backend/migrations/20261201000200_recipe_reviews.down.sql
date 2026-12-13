BEGIN;
DROP FUNCTION recipe_allowed(bigint,bigint,bigint);
DROP FUNCTION review_recipe(bigint,bigint,text,text,boolean,text,text);
DROP VIEW pending_recipe_reviews;
DROP TRIGGER recipe_portions_changed ON recipes;
DROP FUNCTION recipe_portions_changed();
DROP TRIGGER ingredient_changed ON ingredients;
DROP FUNCTION ingredient_changed();
DROP TRIGGER instructions_changed ON recipe_steps;
DROP TRIGGER composition_changed ON recipe_ingredients;
DROP FUNCTION bump_recipe_revision();
-- Older clients have no revision check. Never expose stale decisions to them.
DELETE FROM recipe_restriction_checks c USING recipes r
WHERE c.recipe_id=r.id AND c.recipe_revision<>r.revision;
ALTER TABLE recipe_restriction_checks DROP COLUMN recipe_revision,
    DROP COLUMN review_source, DROP COLUMN reviewed_by;
ALTER TABLE menu_items DROP COLUMN recipe_revision;
ALTER TABLE recipes DROP COLUMN revision;
COMMIT;
