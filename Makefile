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