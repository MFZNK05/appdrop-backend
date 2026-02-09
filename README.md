# AppDrop Backend

A REST API in Go for managing mobile app pages and widgets — a simplified CMS where **Pages** represent screens and **Widgets** are UI components on those screens.

---

## Tech Stack

| Technology | Purpose |
|---|---|
| **Go** | Core language |
| **Gorilla Mux** | HTTP router |
| **pgx/v5** | PostgreSQL driver (connection pooling via `pgxpool`) |
| **PostgreSQL 16** | Database (JSONB for widget config) |
| **Docker Compose** | Local Postgres setup |
| **google/uuid** | UUID generation |
| **godotenv** | Environment variable loading |

---

## Features

### Core (Required)
- [x] Full CRUD for Pages (`GET`, `POST`, `PUT`, `DELETE`)
- [x] Full CRUD for Widgets (create, update, delete, reorder)
- [x] Widget reordering via `POST /pages/:id/widgets/reorder`
- [x] Page route uniqueness validation
- [x] Only one page can be `is_home = true` (auto-swaps)
- [x] Cannot delete the home page
- [x] Widget type validation (`banner`, `product_grid`, `text`, `image`, `spacer`)
- [x] Widget config stored as JSONB, validated if provided
- [x] Cascade delete — deleting a page removes its widgets
- [x] Consistent error responses: `{"error": {"code": "...", "message": "..."}}`
- [x] Proper HTTP status codes (200, 201, 400, 404, 409, 500)

### Bonus
- [x] Pagination on `GET /pages` (`?page=1&limit=10`)
- [x] Filter widgets by type (`GET /pages/:id?widget_type=banner`)
- [x] Request logging middleware (method, path, status, duration)
- [x] Unit tests for validation logic (26 tests)
- [x] E2E API test script (41 tests)

---

## Getting Started

### Prerequisites
- Go 1.22+
- Docker & Docker Compose

### Run

```bash
# 1. Create a .env file in the project root
cat <<EOF > .env
DATABASE_URL=postgres://appdrop:appdrop@localhost:5432/appdrop?sslmode=disable
PORT=8080
EOF

# 2. Start PostgreSQL
docker-compose up -d

# 3. Run database migrations
make migrate

# 4. Start the server
make run
```

Server starts at `http://localhost:8080`.

---

## Project Structure

```
├── cmd/server/main.go        # Entry point — server setup, graceful shutdown
├── internal/
│   ├── models/                # Data models and validation
│   │   ├── page.go            # Page struct, create/update request validation
│   │   ├── widget.go          # Widget struct, type/config validation, reorder
│   │   └── errors.go          # Structured error types (AppError)
│   ├── db/                    # Database layer (PostgreSQL)
│   │   ├── db.go              # Connection pool setup
│   │   ├── page_repo.go       # Page queries (CRUD, pagination, home logic)
│   │   └── widget_repo.go     # Widget queries (CRUD, reorder, type filter)
│   └── http/                  # HTTP layer
│       ├── router.go          # Route definitions (gorilla/mux)
│       ├── pages.go           # Page handlers
│       ├── widgets.go         # Widget handlers
│       ├── helpers.go         # JSON read/write, error responses, UUID parsing
│       └── middleware.go      # Logging and panic recovery
├── migrations/001_init.sql    # Database schema
├── docker-compose.yml         # PostgreSQL container
├── Makefile                   # Build, run, migrate, test commands
└── test_api.sh                # E2E API test script
```

**Separation of concerns:**
- **`models/`** — Pure data: structs, validation rules, error types. No dependencies on DB or HTTP.
- **`db/`** — Database only: SQL queries, transactions, connection pooling. Knows about models but not HTTP.
- **`http/`** — HTTP only: routing, request parsing, response writing. Calls into `db/` layer.

Each layer depends only on the one below it: `http → db → models`.

---

## API Endpoints

### Pages
| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/pages` | List all pages (supports `?page=1&limit=10`) |
| `GET` | `/pages/:id` | Get page with widgets (supports `?widget_type=banner`) |
| `POST` | `/pages` | Create a page |
| `PUT` | `/pages/:id` | Update a page |
| `DELETE` | `/pages/:id` | Delete a page (cascades to widgets) |

### Widgets
| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/pages/:id/widgets` | Add widget to a page |
| `PUT` | `/widgets/:id` | Update a widget |
| `DELETE` | `/widgets/:id` | Delete a widget |
| `POST` | `/pages/:id/widgets/reorder` | Reorder widgets |

---

## Example Requests

```bash
# Create a page
curl -X POST http://localhost:8080/pages \
  -H "Content-Type: application/json" \
  -d '{"name": "Home", "route": "/home", "is_home": true}'

# List pages with pagination
curl http://localhost:8080/pages?page=1&limit=5

# Add a widget
curl -X POST http://localhost:8080/pages/<page-id>/widgets \
  -H "Content-Type: application/json" \
  -d '{"type": "banner", "config": {"title": "Welcome"}}'

# Reorder widgets
curl -X POST http://localhost:8080/pages/<page-id>/widgets/reorder \
  -H "Content-Type: application/json" \
  -d '{"widget_ids": ["<id-1>", "<id-2>", "<id-3>"]}'

# Filter widgets by type
curl http://localhost:8080/pages/<page-id>?widget_type=banner

# Update a widget
curl -X PUT http://localhost:8080/widgets/<widget-id> \
  -H "Content-Type: application/json" \
  -d '{"type": "text", "config": {"content": "Updated"}}'

# Delete a widget
curl -X DELETE http://localhost:8080/widgets/<widget-id>
```

---

## Running Tests

```bash
# Unit tests (validation logic)
make test

# E2E API tests (requires running server)
bash test_api.sh
```

---

## Makefile Commands

| Command | Description |
|---------|-------------|
| `make run` | Run the server |
| `make build` | Build binary to `bin/server` |
| `make test` | Run unit tests |
| `make migrate` | Apply database migrations |
| `make docker-up` | Start PostgreSQL container |
| `make docker-down` | Stop PostgreSQL container |
