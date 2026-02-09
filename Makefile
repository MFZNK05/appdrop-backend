.PHONY: build run test migrate docker-up docker-down clean

# Build the server binary
build:
	go build -o bin/server ./cmd/server

# Run the server (dev mode)
run:
	go run ./cmd/server

# Run tests
test:
	go test -v ./...

# Run database migration
migrate:
	@echo "Running migrations..."
	PGPASSWORD=appdrop psql -h localhost -U appdrop -d appdrop -f migrations/001_init.sql
	@echo "Migrations complete."

# Start PostgreSQL via Docker
docker-up:
	docker-compose up -d

# Stop PostgreSQL
docker-down:
	docker-compose down

# Remove build artifacts
clean:
	rm -rf bin/
