BEGIN;
ALTER TABLE recipes ADD COLUMN revision bigint NOT NULL DEFAULT 1;
ALTER TABLE menu_items ADD COLUMN recipe_revision bigint NOT NULL DEFAULT 1;
ALTER TABLE recipe_restriction_checks
    ADD COLUMN recipe_revision bigint NOT NULL DEFAULT 1,
    ADD COLUMN review_source text NOT NULL DEFAULT 'legacy' CHECK (btrim(review_source) <> ''),
    ADD COLUMN reviewed_by text NOT NULL DEFAULT CURRENT_USER;
ALTER TABLE recipe_restriction_checks ALTER COLUMN review_source DROP DEFAULT;
ALTER TABLE recipe_restriction_checks ALTER COLUMN recipe_revision DROP DEFAULT;

-- Keep the previous decision for inspection, but never apply it to a new revision.
CREATE FUNCTION bump_recipe_revision() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP <> 'INSERT' THEN
        UPDATE recipes SET revision=revision+1 WHERE id=OLD.recipe_id;
    END IF;
    IF TG_OP = 'INSERT' OR (TG_OP='UPDATE' AND NEW.recipe_id <> OLD.recipe_id) THEN
        UPDATE recipes SET revision=revision+1 WHERE id=NEW.recipe_id;
    END IF;
    RETURN NULL;
END $$;
CREATE TRIGGER composition_changed AFTER INSERT OR UPDATE OR DELETE ON recipe_ingredients
FOR EACH ROW EXECUTE FUNCTION bump_recipe_revision();
CREATE TRIGGER instructions_changed AFTER INSERT OR UPDATE OR DELETE ON recipe_steps
FOR EACH ROW EXECUTE FUNCTION bump_recipe_revision();

CREATE FUNCTION recipe_portions_changed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.revision := OLD.revision + 1;
    RETURN NEW;
END $$;
CREATE TRIGGER recipe_portions_changed BEFORE UPDATE OF base_portions ON recipes
FOR EACH ROW WHEN (OLD.base_portions IS DISTINCT FROM NEW.base_portions)
EXECUTE FUNCTION recipe_portions_changed();

CREATE FUNCTION ingredient_changed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE recipes SET revision=revision+1
    WHERE id IN (SELECT recipe_id FROM recipe_ingredients WHERE ingredient_id=NEW.id);
    RETURN NULL;
END $$;
CREATE TRIGGER ingredient_changed AFTER UPDATE OF name, base_unit ON ingredients
FOR EACH ROW WHEN (OLD.name IS DISTINCT FROM NEW.name OR OLD.base_unit IS DISTINCT FROM NEW.base_unit)
EXECUTE FUNCTION ingredient_changed();

CREATE VIEW pending_recipe_reviews AS
SELECT r.id AS recipe_id, r.title, r.revision, u.kind, u.term
FROM recipes r CROSS JOIN (
    SELECT DISTINCT lower(btrim(type)) AS kind, lower(btrim(value)) AS term
    FROM user_restrictions WHERE btrim(value) <> ''
) u
WHERE r.review_status='approved' AND NOT EXISTS (
    SELECT FROM recipe_restriction_checks c WHERE c.recipe_id=r.id
    AND c.recipe_revision=r.revision AND c.restriction_type=u.kind AND c.restriction_value=u.term
);

-- Only database reviewers can record a decision. A stale review cannot be submitted.
CREATE FUNCTION review_recipe(bigint, bigint, text, text, boolean, text, text)
RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    PERFORM 1 FROM recipes WHERE id=$1 AND revision=$2 FOR UPDATE;
    IF NOT FOUND THEN RAISE EXCEPTION 'Missing recipe or outdated revision'; END IF;
    INSERT INTO recipe_restriction_checks (
        recipe_id, recipe_revision, restriction_type, restriction_value,
        is_compatible, review_source, review_notes
    ) VALUES ($1,$2,lower(btrim($3)),lower(btrim($4)),$5,btrim($6),btrim($7))
    ON CONFLICT (recipe_id,restriction_type,restriction_value) DO UPDATE SET
        recipe_revision=excluded.recipe_revision, is_compatible=excluded.is_compatible,
        review_source=excluded.review_source, review_notes=excluded.review_notes,
        reviewed_at=now(), reviewed_by=CURRENT_USER;
END $$;
REVOKE EXECUTE ON FUNCTION review_recipe(bigint,bigint,text,text,boolean,text,text) FROM PUBLIC;

-- One predicate for selection, saving, reopening menus and shopping lists.
CREATE FUNCTION recipe_allowed(p_recipe bigint, p_revision bigint, p_user bigint)
RETURNS boolean LANGUAGE sql STABLE AS $$
    SELECT NOT EXISTS (
        SELECT FROM user_restrictions ur WHERE ur.user_id=p_user AND NOT EXISTS (
            SELECT FROM recipe_restriction_checks c
            WHERE c.recipe_id=p_recipe AND c.recipe_revision=p_revision AND c.is_compatible
            AND c.restriction_type=lower(btrim(ur.type))
            AND c.restriction_value=lower(btrim(ur.value))
        )
    ) AND NOT EXISTS (
        SELECT FROM recipe_appliances a WHERE a.recipe_id=p_recipe AND NOT EXISTS (
            SELECT FROM user_kitchen_appliances k
            WHERE k.user_id=p_user AND k.appliance_id=a.appliance_id
        )
    )
$$;
COMMIT;
