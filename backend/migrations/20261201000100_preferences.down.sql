BEGIN;
DROP TABLE recipe_appliances, user_kitchen_appliances;
DROP TABLE kitchen_appliances, user_favorites;
DROP INDEX user_restrictions_normalized_key;
COMMIT;
