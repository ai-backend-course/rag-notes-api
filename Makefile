# 🧱 Makefile for Notes API Template

DB_URL=postgres://postgres:password@localhost:5432/notes?sslmode=disable
MIGRATIONS_PATH=./migrations

# Run migrations up
migrate-up:
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" up

# Run migrations down
migrate-down:
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" down

# Run the Go app
run:
	PORT=8080 go run main.go

# Run tests
test:
	go test ./... -v
