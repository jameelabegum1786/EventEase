# EventEase – Event Management System (Go + PostgreSQL)

EventEase is a production-style REST API backend for managing events, built with **Golang**, **Gin**, **GORM**, **PostgreSQL**, and **Swaggo (Swagger UI)**.

It connects directly to your existing local PostgreSQL server, **automatically creates the `eventease_db` database** if it does not exist, **auto-migrates the `events` table**, seeds 3 sample events on first run (only if empty), and exposes complete CRUD endpoints with consistent JSON responses and interactive Swagger documentation.

---

## Project Objectives

- Demonstrate clean, idiomatic Go backend architecture suitable for technical interviews.
- Eliminate manual database/table setup through automatic database creation and GORM migrations.
- Provide strict input validation, structured error handling, proper HTTP status codes, and full Swagger/OpenAPI documentation.

## Features

- **Automatic PostgreSQL Database Creation** (`eventease_db`) without deleting or overwriting existing data.
- **Automatic Table Migration** (`events`) via GORM `AutoMigrate`.
- **Idempotent Sample Data Seeding** (3 sample events inserted only when `events` is empty).
- **Full CRUD REST APIs** (`POST`, `GET`, `GET/:id`, `PUT/:id`, `DELETE/:id`).
- **Health Check Endpoint** (`GET /health`) that verifies live PostgreSQL connectivity.
- **Duplicate Detection** (`409 Conflict` when an event with the same title, location, and date already exists).
- **Consistent JSON Response Envelope** (`success`, `message`, `data`).
- **Request Logging & JSON Panic Recovery Middleware**.
- **Interactive Swagger UI** generated with Swaggo.
- **Graceful Server Shutdown** on `SIGINT`/`SIGTERM`.

## Technology Stack

| Layer | Technology |
| --- | --- |
| Language | Go |
| Web Framework | Gin (`github.com/gin-gonic/gin`) |
| ORM | GORM (`gorm.io/gorm`, `gorm.io/driver/postgres`) |
| Database | PostgreSQL |
| API Docs | Swaggo (`swaggo/swag`, `swaggo/gin-swagger`, `swaggo/files`) |

## Folder Structure

```text
EventEase/
├── config/
│   ├── database.go          # .env loader, auto DB creation, GORM connect, AutoMigrate, seed
│   └── database_test.go     # Unit tests for config helpers
├── controllers/
│   ├── event_controller.go  # CRUD + health check handlers with Swagger annotations
│   └── event_controller_test.go
├── docs/
│   ├── docs.go              # Generated Swagger Go package
│   ├── swagger.json         # Generated OpenAPI JSON
│   └── swagger.yaml         # Generated OpenAPI YAML
├── middleware/
│   └── logger.go            # Request logging & JSON panic recovery middleware
├── models/
│   ├── event.go             # Event GORM model, request DTO, validation, response structs
│   └── event_test.go        # Unit tests for validation logic
├── routes/
│   └── routes.go            # Gin router, middleware, Swagger, and API route registration
├── .env.example             # Sample environment variables (safe to commit)
├── .gitignore               # Excludes .env, binaries, secrets, and temp files
├── go.mod
├── go.sum
├── main.go                  # Application entry point and graceful shutdown
└── README.md
```

## Automatic PostgreSQL Database Creation

On startup, `config.ConnectDatabase` performs these steps safely:

1. Connects to the default PostgreSQL database named `postgres` using `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, and `DB_SSLMODE`.
2. Checks `pg_database` to see whether `eventease_db` exists.
3. If `eventease_db` does not exist, executes `CREATE DATABASE "eventease_db"` automatically.
4. If `eventease_db` already exists, reuses it without modifying or dropping anything.
5. Connects to `eventease_db` through GORM.
6. Runs `db.AutoMigrate(&models.Event{})` to create/update the `events` table safely.
7. Seeds 3 sample events **only if** the `events` table has `0` rows:
   - AI Technology Conference – Hyderabad
   - Web Development Workshop – Vijayawada
   - Startup Innovation Summit – Bengaluru

## Environment Configuration

Copy `.env.example` to `.env` and fill in your local PostgreSQL password:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_postgres_password_here
DB_NAME=eventease_db
DB_SSLMODE=disable
SERVER_PORT=8080
```

> **Security Note:** `.env` is listed in `.gitignore` and must never be committed to GitHub.

## How to Run

```powershell
# 1. Tidy dependencies
go mod tidy

# 2. (Optional) Regenerate Swagger documentation after editing annotations
swag init -g main.go -o docs

# 3. Run unit tests
go test ./...

# 4. Build the application
go build ./...

# 5. Start the server
go run main.go
```

Once running:

- **Base URL:** `http://localhost:8080`
- **Health Check:** `http://localhost:8080/health`
- **Events API:** `http://localhost:8080/api/events`
- **Swagger UI:** `http://localhost:8080/swagger/index.html`

## API Endpoints

| Method | Endpoint | Description | Success Status |
| --- | --- | --- | --- |
| `GET` | `/health` | Check API and PostgreSQL health | `200 OK` |
| `POST` | `/api/events` | Create a new event | `201 Created` |
| `GET` | `/api/events` | Retrieve all events | `200 OK` |
| `GET` | `/api/events/{id}` | Retrieve an event by ID | `200 OK` |
| `PUT` | `/api/events/{id}` | Update an existing event | `200 OK` |
| `DELETE` | `/api/events/{id}` | Delete an event by ID | `200 OK` |

### Response Format

Success:

```json
{
  "success": true,
  "message": "Event created successfully",
  "data": {
    "id": 1,
    "title": "AI Technology Conference",
    "description": "A conference about Artificial Intelligence and emerging technologies",
    "location": "Hyderabad",
    "event_date": "2027-01-15T10:00:00Z",
    "category": "Technology",
    "capacity": 200,
    "price": 499,
    "created_at": "2026-12-22T12:00:00Z",
    "updated_at": "2026-12-22T12:00:00Z"
  }
}
```

Error:

```json
{
  "success": false,
  "message": "Event not found"
}
```

### Sample API Requests (PowerShell)

**Create Event:**

```powershell
$body = @{
  title       = "Cloud Native Summit"
  description = "Deep dive into Go microservices and cloud-native architecture"
  location    = "Chennai"
  event_date  = "2027-05-20T09:00:00Z"
  category    = "Technology"
  capacity    = 150
  price       = 599
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/events" -Method Post -ContentType "application/json" -Body $body
```

**Get All Events:**

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/events" -Method Get
```

**Get Event By ID:**

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/events/1" -Method Get
```

**Update Event:**

```powershell
$updateBody = @{
  title       = "Cloud Native Summit 2027"
  description = "Updated description for Go microservices summit"
  location    = "Chennai"
  event_date  = "2027-05-21T09:00:00Z"
  category    = "Technology"
  capacity    = 180
  price       = 699
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/events/1" -Method Put -ContentType "application/json" -Body $updateBody
```

**Delete Event:**

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/events/1" -Method Delete
```

### HTTP Status Codes

- `200 OK` – Successful read, update, delete, or health check.
- `201 Created` – Event created successfully.
- `400 Bad Request` – Malformed JSON, missing required fields, invalid date, non-positive capacity, negative price, or invalid event ID.
- `404 Not Found` – Event ID or route does not exist.
- `409 Conflict` – Duplicate event with the same title, location, and date.
- `500 Internal Server Error` – Database or unexpected server error.

## Testing Instructions

Run all Go unit tests:

```powershell
go test -v ./...
```

Verify formatting and build:

```powershell
gofmt -l .
go build ./...
```

## Capturing Swagger Screenshots

1. Start the backend server with `go run main.go`.
2. Open `http://localhost:8080/swagger/index.html` in your browser.
3. Take a full-page screenshot showing the **EventEase API** header, schemas, and all 6 endpoints.
4. Click an endpoint (e.g., `POST /api/events` or `GET /api/events`), click **Try it out**, then **Execute**, and capture screenshots showing the `200`/`201` responses.
5. On Windows, press `Win + Shift + S` to capture clean region screenshots.

## GitHub Submission Instructions

```powershell
# Confirm .env is NOT staged
git status

# Create a new empty repository on GitHub, then link and push:
git remote add origin https://github.com/<your-username>/EventEase.git
git branch -M main
git push -u origin main
```

