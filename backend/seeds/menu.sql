-- Optional development catalog. Run after ingredients.sql and recipes.sql.
BEGIN;
INSERT INTO categories(name) VALUES ('Крупы'), ('Хлеб') ON CONFLICT DO NOTHING;
INSERT INTO ingredients(name,category_id,base_unit,calories_per_100g,protein_per_100g,fat_per_100g,carbs_per_100g)
SELECT x.name,c.id,x.unit,x.kcal,x.protein,x.fat,x.carbs FROM (VALUES
 ('Банан','Фрукты','g',89,1.1,0.3,22.8),
 ('Йогурт натуральный','Молочные продукты','g',61,3.5,3.3,4.7),
 ('Молоко','Молочные продукты','ml',52,2.8,2.5,4.7),
 ('Творог','Молочные продукты','g',121,17,5,1.8),
 ('Сыр','Молочные продукты','g',350,25,27,1.5),
 ('Хлеб цельнозерновой','Хлеб','g',247,13,4,41),
 ('Овсяные хлопья','Крупы','g',370,13,7,60),
 ('Картофель','Овощи','g',77,2,0.1,17),
 ('Морковь','Овощи','g',41,0.9,0.2,10)
) x(name,category,unit,kcal,protein,fat,carbs)
JOIN categories c ON c.name=x.category
ON CONFLICT(name) DO NOTHING;

DO $$
DECLARE dish record; rid bigint;
BEGIN
 FOR dish IN SELECT * FROM (VALUES
 ('curd_banana','Творог с бананом и йогуртом',6,'breakfast',NULL,
  '{"Творог":150,"Банан":90,"Йогурт натуральный":40}',
  ARRAY['Очистите банан и разомните половину вилкой.','Смешайте пюре с творогом и йогуртом. Добавьте оставшийся банан кружочками.']),
 ('carrot_apple','Морковный салат с яблоком',12,'lunch',NULL,
  '{"Морковь":100,"Яблоко":100,"Йогурт натуральный":40}',
  ARRAY['Вымойте морковь и яблоко. Очистите морковь, удалите сердцевину яблока.','Натрите на крупной тёрке, перемешайте с йогуртом.']),
 ('cheese_sandwich','Бутерброд с сыром и томатами',7,'breakfast',NULL,
  '{"Хлеб цельнозерновой":70,"Сыр":35,"Помидор":90}',
  ARRAY['Вымойте помидор и нарежьте кружочками.','Выложите на хлеб тонкие ломтики сыра и помидор.']),
 ('cucumber_curd','Творожная намазка с огурцом',8,'dinner',NULL,
  '{"Огурец":80,"Творог":120,"Хлеб цельнозерновой":60}',
  ARRAY['Вымойте и мелко нарежьте огурец.','Разомните творог, перемешайте с огурцом и подайте на хлебе.']),
 ('fruit_bowl','Фруктовый салат с йогуртом',8,'snack',NULL,
  '{"Яблоко":100,"Банан":80,"Йогурт натуральный":80}',
  ARRAY['Вымойте яблоко, удалите сердцевину. Очистите банан.','Нарежьте фрукты кубиками и заправьте йогуртом.']),
 ('tomato_cheese','Салат из томатов с сыром',9,'dinner',NULL,
  '{"Помидор":180,"Сыр":50,"Йогурт натуральный":30}',
  ARRAY['Вымойте помидоры и нарежьте дольками.','Добавьте нарезанный кубиками сыр. Перемешайте с йогуртом.']),
 ('cold_soup','Холодный огуречный суп',12,'lunch',NULL,
  '{"Огурец":160,"Йогурт натуральный":200,"Морковь":40}',
  ARRAY['Вымойте овощи. Очистите морковь. Натрите овощи на мелкой тёрке.','Смешайте с охлаждённым йогуртом и подайте сразу.']),
 ('oats','Овсяная каша с яблоком',20,'breakfast','stove',
  '{"Молоко":220,"Овсяные хлопья":50,"Яблоко":80}',
  ARRAY['Вымойте яблоко, удалите сердцевину и нарежьте кубиками.','Доведите молоко до кипения, всыпьте хлопья. Варите на слабом огне по инструкции на упаковке, помешивая.','Добавьте яблоко за пару минут до готовности.']),
 ('potatoes','Запечённый картофель с сыром',55,'dinner','oven',
  '{"Картофель":280,"Сыр":40}',
  ARRAY['Разогрейте духовку до 200 °C. Вымойте картофель и нарежьте дольками.','Разложите на пергаменте. Запекайте около 40 минут до мягкости.','Посыпьте тёртым сыром и верните в духовку на 5 минут.']),
 ('smoothie','Банановый смузи',5,'snack','blender',
  '{"Банан":120,"Молоко":160}',
  ARRAY['Очистите и нарежьте банан.','Взбейте с молоком в блендере до однородности.'])
 ) AS v(code,title,minutes,meal,appliance,composition,steps)
 LOOP
  IF EXISTS(SELECT FROM recipe_sources WHERE provider='smartchef_demo' AND external_id=dish.code) THEN CONTINUE; END IF;
  INSERT INTO recipes(title,cooking_time_minutes,base_portions,review_status)
  VALUES (dish.title,dish.minutes,1,'approved') RETURNING id INTO rid;
  INSERT INTO recipe_sources(recipe_id,provider,external_id) VALUES(rid,'smartchef_demo',dish.code);
  INSERT INTO recipe_meal_types VALUES(rid,dish.meal);
  IF dish.appliance IS NOT NULL THEN INSERT INTO recipe_appliances VALUES(rid,dish.appliance); END IF;
  INSERT INTO recipe_steps(recipe_id,step_number,text)
    SELECT rid,n,step FROM unnest(dish.steps) WITH ORDINALITY AS s(step,n);
  INSERT INTO recipe_ingredients(recipe_id,ingredient_id,quantity,unit)
    SELECT rid,i.id,j.value::numeric,CASE WHEN j.key='Молоко' THEN 'ml' ELSE 'g' END
    FROM jsonb_each_text(dish.composition::jsonb) j
    LEFT JOIN ingredients i ON i.name=j.key AND i.base_unit=CASE WHEN j.key='Молоко' THEN 'ml' ELSE 'g' END;
 END LOOP;
END $$;
COMMIT;
