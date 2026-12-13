BEGIN;
LOCK TABLE user_restrictions IN SHARE ROW EXCLUSIVE MODE;
-- Preserve the first id (including references in existing clients).
WITH numbered AS (
    SELECT id, row_number() OVER (
        PARTITION BY user_id, type, lower(btrim(value)) ORDER BY id
    ) AS occurrence FROM user_restrictions
)
DELETE FROM user_restrictions u USING numbered n
WHERE u.id = n.id AND n.occurrence > 1;

CREATE UNIQUE INDEX user_restrictions_normalized_key
    ON user_restrictions(user_id, type, lower(btrim(value)));

CREATE TABLE user_favorites (
    user_id bigint REFERENCES users(id) ON DELETE CASCADE,
    ingredient_id bigint REFERENCES ingredients(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, ingredient_id)
);

CREATE TABLE kitchen_appliances (
    id text PRIMARY KEY,
    name text NOT NULL,
    description text NOT NULL,
    display_order integer NOT NULL UNIQUE
);
INSERT INTO kitchen_appliances VALUES
 ('stove','Плита','Варка и жарка',1),
 ('oven','Духовой шкаф','Запекание и выпечка',2),
 ('microwave','Микроволновка','Быстрый разогрев',3),
 ('blender','Блендер','Смузи, супы и соусы',4),
 ('multicooker','Мультиварка','Каши и тушёные блюда',5),
 ('air_fryer','Аэрогриль','Запекание горячим воздухом',6),
 ('grill','Гриль','Овощи, рыба и мясо на гриле',7),
 ('food_processor','Кухонный комбайн','Нарезка и измельчение',8),
 ('coffee_machine','Кофемашина','Приготовление кофе',9),
 ('mixer','Миксер','Взбивание и замес теста',10);

CREATE TABLE user_kitchen_appliances (
    user_id bigint REFERENCES users(id) ON DELETE CASCADE,
    appliance_id text REFERENCES kitchen_appliances(id),
    PRIMARY KEY (user_id, appliance_id)
);
CREATE TABLE recipe_appliances (
    recipe_id bigint REFERENCES recipes(id) ON DELETE CASCADE,
    appliance_id text REFERENCES kitchen_appliances(id),
    PRIMARY KEY (recipe_id, appliance_id)
);
COMMIT;
