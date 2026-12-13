package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"smartchef/internal/domain"
	"smartchef/internal/middleware"
	"smartchef/internal/repository"
	"smartchef/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type testCatalog struct{}

func (testCatalog) Quote(_ context.Context, name, unit string, qty float64) (*domain.Offer, error) {
	if name != "Яблоко" || unit != "g" {
		return nil, nil
	}
	return &domain.Offer{ProductID: 222, Name: "Яблоки", Unit: "кг", Quantity: qty / 1000, UnitKopecks: 20000, TotalKopecks: int64(qty * 20)}, nil
}

// Use a disposable schema and a single connection, including for the HTTP handlers.
func TestPlanningPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration tests")
	}
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	schema := pq.QuoteIdentifier(fmt.Sprintf("smartchef_test_%d", time.Now().UnixNano()))
	db.MustExec("CREATE SCHEMA " + schema)
	defer func() { db.Exec("ROLLBACK"); db.MustExec("DROP SCHEMA " + schema + " CASCADE") }()
	db.MustExec("SET search_path TO " + schema)
	run := func(path string) {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(string(raw)); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	migrations, err := filepath.Glob("../../migrations/*.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range migrations {
		if strings.Contains(path, "20261201000100") {
			db.MustExec(`INSERT INTO users (id,email,password_hash) VALUES (42,'first@example.test','-'),(43,'second@example.test','-');
   INSERT INTO user_restrictions(user_id,type,value) VALUES
    (43,'diet',' Молоко '),(43,'diet','молоко'),(43,'dislike','Молоко')`)
		}
		run(path)
	}
	var ids string
	if err = db.Get(&ids, "SELECT string_agg(id::text,',' ORDER BY id) FROM user_restrictions"); err != nil || ids != "1,3" {
		t.Fatalf("dedup: %s %v", ids, err)
	}
	run("../../seeds/ingredients.sql")
	run("../../seeds/recipes.sql")
	run("../../seeds/menu.sql")
	run("../../seeds/menu.sql")

	gin.SetMode(gin.TestMode)
	users := repository.NewUserRepository(db)
	recipes := repository.NewRecipeRepository(db)
	menus := service.NewMenuGenerationService(recipes, repository.NewMenuRepository(db), service.NewRecipeSelectionService())
	lists := service.NewShoppingListGenerationService(repository.NewShoppingListRepository(db), testCatalog{})
	router := SetupRouter(NewUserHandler(users), NewPreferencesHandler(repository.NewPreferencesRepository(db)),
		&AuthHandler{}, &EmailVerificationHandler{}, &ResendVerificationHandler{}, &LoginHandler{}, NewMeHandler(users),
		middleware.RequireAuth(fakeMeJWTValidator{}, fakeMeSessionChecker{}), NewCategoryHandler(repository.NewCategoryRepository(db)),
		NewIngredientHandler(repository.NewIngredientRepository(db)), NewInventoryHandler(repository.NewInventoryRepository(db)),
		&MealPlanHandler{}, NewRecipeHandler(recipes), NewMenuHandler(menus), NewShoppingListHandler(lists))
	request := func(method, path, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		if want != 401 && path != "/kitchen-appliances" {
			req.Header.Set("Authorization", "Bearer test-token")
		}
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want || (want == 204 && rec.Body.Len() != 0) {
			t.Fatalf("%s %s: got %d %s, expected %d", method, path, rec.Code, rec.Body.String(), want)
		}
		return rec.Body.String()
	}
	check := func(got, want string) {
		t.Helper()
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	contains := func(got, want string) {
		t.Helper()
		if !strings.Contains(got, want) {
			t.Fatalf("%s missing from %s", want, got)
		}
	}
	const rs = "/users/42/restrictions"
	const fs = "/users/42/favorites"
	const ks = "/users/42/kitchen-settings"
	const gen = "/menus/generate"
	const input = `{"dish_count":1,"max_cooking_minutes":60,"prefer_inventory":true}`
	check(request("GET", rs, "", 200), "[]")
	check(request("GET", fs, "", 200), `{"ingredient_ids":[]}`)
	check(request("GET", ks, "", 200), `{"appliance_ids":[]}`)
	contains(request("GET", "/kitchen-appliances", "", 200), `"id":"mixer"`)
	for _, path := range []string{rs, fs, ks} {
		request("GET", path, "", 401)
		request("GET", strings.Replace(path, "42", "43", 1), "", 403)
	}
	request("DELETE", rs+"/1", "", 401)
	request("DELETE", "/users/43/restrictions/1", "", 403)
	request("DELETE", rs+"/1", "", 404)
	request("DELETE", rs+"/0", "", 400)
	request("DELETE", "/users/x/restrictions/1", "", 400)
	request("DELETE", rs+"/bad", "", 400)
	request("POST", rs, `{"type":"allergy","value":"  "}`, 400)
	request("POST", rs, `{"type":"allergy","value":"`+strings.Repeat("я", 256)+`"}`, 400)
	request("POST", rs, `{"type":"favorite","value":"орех"}`, 400)
	request("POST", fs, `{"ingredient_id":99999}`, 404)
	request("POST", fs, `{"ingredient_id":0}`, 400)
	request("POST", "/users/43/favorites", `{"ingredient_id":3}`, 403)
	request("POST", fs, `{"ingredient_id":3}`, 201)
	request("POST", fs, `{"ingredient_id":3}`, 409)
	check(request("GET", fs, "", 200), `{"ingredient_ids":[3]}`)
	// No family size yet. A favorite alone must not block selection.
	contains(request("POST", gen, input, 201), `"servings":1`)
	request("DELETE", fs+"/3", "", 204)
	request("DELETE", fs+"/3", "", 404)
	check(request("GET", fs, "", 200), `{"ingredient_ids":[]}`)
	contains(request("PATCH", "/users/42", `{"name":" Саша ","family_size":2}`, 200), `"name":"Саша"`)
	contains(request("GET", "/users/42", "", 200), `"name":"Саша"`)
	const devices = `{"appliance_ids":["oven","blender"]}`
	request("PUT", "/users/43/kitchen-settings", devices, 403)
	check(request("PUT", ks, `{"appliance_ids":["blender","oven","blender"]}`, 200), devices)
	check(request("PUT", ks, devices, 200), devices)
	for _, bad := range []string{`{"appliance_ids":["oven","bad"]}`, `{"appliance_ids":[1]}`, `{"appliance_ids":null}`, `{}`, `[]`} {
		request("PUT", ks, bad, 400)
		check(request("GET", ks, "", 200), devices)
	}
	check(request("PUT", ks, `{"appliance_ids":[]}`, 200), `{"appliance_ids":[]}`)
	check(request("GET", ks, "", 200), `{"appliance_ids":[]}`)
	request("POST", gen, `{"dish_count":11,"max_cooking_minutes":60}`, 400)
	request("POST", gen, `{"dish_count":1,"max_cooking_minutes":60,"meal_types":["other"]}`, 400)
	request("POST", gen, `{"dish_count":1,"max_cooking_minutes":1}`, 422)
	request("POST", gen, `{"dish_count":10,"max_cooking_minutes":60}`, 201)

	var restriction domain.UserRestriction
	if err = json.Unmarshal([]byte(request("POST", rs, `{"type":"allergy","value":"  Молоко  "}`, 201)), &restriction); err != nil {
		t.Fatal(err)
	}
	check(restriction.Value, "Молоко")
	request("POST", rs, `{"type":"allergy","value":"молоко"}`, 409)
	contains(request("GET", rs, "", 200), `"value":"Молоко"`)
	contains(request("POST", gen, input, 422), "verification")
	db.MustExec(`SELECT review_recipe(id,revision,'allergy','Молоко',false,'test','negative') FROM recipes WHERE id=2`)
	request("POST", gen, input, 422)
	db.MustExec(`SELECT review_recipe(id,revision,'allergy','Молоко',true,'test','positive') FROM recipes WHERE id=3;
 INSERT INTO recipe_appliances VALUES (3,'oven'),(3,'blender')`)
	request("PUT", ks, `{"appliance_ids":["oven"]}`, 200)
	request("POST", gen, input, 422)
	request("PUT", ks, devices, 200)
	request("POST", gen, `{"dish_count":2,"max_cooking_minutes":60}`, 422)
	var diet domain.UserRestriction
	if err = json.Unmarshal([]byte(request("POST", rs, `{"type":"diet","value":"молоко"}`, 201)), &diet); err != nil {
		t.Fatal(err)
	}
	request("POST", gen, input, 422)
	request("DELETE", fmt.Sprintf("%s/%d", rs, diet.ID), "", 204)
	request("POST", "/inventory", `{"ingredient_id":3,"quantity":65,"unit":"g"}`, 201)
	request("POST", "/inventory", `{"ingredient_id":3,"quantity":800,"unit":"g","expiration_date":"2000-01-01T10:00:00Z"}`, 201)
	var menu domain.Menu
	if err = json.Unmarshal([]byte(request("POST", gen, input, 201)), &menu); err != nil {
		t.Fatal(err)
	}
	if len(menu.Items) != 1 || menu.Items[0].RecipeID != 3 || menu.Items[0].Servings != 2 {
		t.Fatalf("menu: %+v", menu)
	}
	menuURL := fmt.Sprintf("/menus/%d", menu.ID)
	request("GET", menuURL, "", 200)
	body := fmt.Sprintf(`{"menu_id":%d}`, menu.ID)
	const makeList = "/shopping-lists/generate"
	data := request("POST", makeList, body, 201)
	contains(data, `"quantity_to_buy":295`)
	contains(data, `"subtotal_kopecks":5900`)
	request("POST", makeList, body, 409)
	var result struct{ ID int64 }
	if err = json.Unmarshal([]byte(data), &result); err != nil {
		t.Fatal(err)
	}
	listURL := fmt.Sprintf("/shopping-lists/%d", result.ID)
	request("GET", listURL, "", 200)
	request("POST", listURL+"/refresh-prices", "", 200)
	request("PUT", ks, `{"appliance_ids":[]}`, 200)
	request("GET", listURL, "", 409)
	request("GET", menuURL, "", 409)
	request("PUT", ks, devices, 200)
	db.MustExec("UPDATE recipe_ingredients SET quantity=200 WHERE recipe_id=3")
	request("GET", "/menus/latest", "", 409)
	request("POST", makeList, body, 409)
	request("POST", gen, input, 422)
	if _, err = db.Exec(`SELECT review_recipe(recipe_id,recipe_revision,'allergy','молоко',true,'test','stale') FROM recipe_restriction_checks WHERE recipe_id=3`); err == nil {
		t.Fatal("stale review accepted")
	}
	db.MustExec(`SELECT review_recipe(recipe_id,revision,kind,term,true,'test','rechecked') FROM pending_recipe_reviews WHERE recipe_id=3`)
	request("POST", gen, input, 201)
	request("GET", listURL, "", 409)
	db.MustExec("UPDATE recipes SET base_portions=2 WHERE id=3")
	request("POST", gen, input, 422)
	request("DELETE", fmt.Sprintf("%s/%d", rs, restriction.ID), "", 204)
	check(request("GET", rs, "", 200), "[]")
	db.MustExec("UPDATE menus SET user_id=43 WHERE id=$1", menu.ID)
	request("GET", menuURL, "", 404)
	request("POST", makeList, body, 404)
	// Only the very last recipe has the requested meal type.
	db.MustExec(`INSERT INTO recipes(title,base_portions,cooking_time_minutes,review_status)
 SELECT 'additional '||n,1,1,'approved' FROM generate_series(1,505) n;
 INSERT INTO recipe_ingredients(recipe_id,ingredient_id,quantity,unit)
 SELECT id,3,100,'g' FROM recipes WHERE title LIKE 'additional %';
 INSERT INTO recipe_steps(recipe_id,step_number,text)
 SELECT id,1,'Нарежьте яблоко' FROM recipes WHERE title LIKE 'additional %';
 INSERT INTO recipe_meal_types SELECT max(id),'dinner' FROM recipes`)
	contains(request("POST", gen, `{"dish_count":1,"max_cooking_minutes":1,"meal_types":["dinner"]}`, 201), "additional 505")
	// Roll back and reapply only this change set in the disposable schema.
	for i := len(migrations) - 1; i >= 0; i-- {
		if strings.Contains(migrations[i], "20261201") {
			run(strings.Replace(migrations[i], ".up.", ".down.", 1))
		}
	}
	for _, path := range migrations {
		if strings.Contains(path, "20261201") {
			run(path)
		}
	}
	request("GET", ks, "", http.StatusOK)
}
