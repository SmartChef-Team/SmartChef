# Поднять локальную базу данных в Docker (Postgres + Adminer)
up:
	docker compose up -d

# Остановить базу данных
down:
	docker compose down

# Запустить бэкенд на Go
run:
	cd backend && go run cmd/api/main.go

# Запустить тесты бэкенда
test:
	cd backend && go test ./...

# Запустить линтер (проверка стиля кода)
lint:
	cd backend && golangci-lint run

# Применить миграции (после make up)
migrate-up:
	docker compose run --rm migrate up

# Показать текущую версию схемы
migrate-version:
	docker compose run --rm migrate version

# Загрузить демонстрационные ингредиенты в локальную БД
seed-ingredients:
	docker compose exec -T db sh -c 'psql -v ON_ERROR_STOP=1 -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"' < backend/seeds/ingredients.sql
