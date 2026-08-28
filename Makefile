run:
	go run cmd/api/main.go

migrate:
	go run cmd/migrate/main.go up

migrate-up:
	go run cmd/migrate/main.go up

migrate-down:
	go run cmd/migrate/main.go down

migrate-force:
	go run cmd/migrate/main.go force $(version)

build:
	go build -o bin/api cmd/api/main.go
