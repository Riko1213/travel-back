DATABASE_URL=postgres://postgres:20021213riko@localhost:5432/travel?sslmode=disable
run:
	go run ./cmd/api

test:
	go test ./...

migrate:
	migrate -path db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path db/migrations -database "$(DATABASE_URL)" down 1

migrate-create:
	migrate create -ext sql -dir db/migrations -seq $(name)