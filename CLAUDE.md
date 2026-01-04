# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Commands

### Running the Application
```bash
go run main.go
```
Server starts on port 8080 at `http://localhost:8080`

### Dependency Management
```bash
go mod tidy        # Install/update dependencies
go mod vendor      # Update vendored dependencies
```

### Testing
```bash
go test ./...                     # Run all tests
go test -v ./...                  # Run with verbose output
go test ./infrastructure/db       # Run database layer tests
go test -run TestName ./...       # Run specific test by name
```

Tests use sqlmock (DATA-DOG/go-sqlmock) for mocking database queries. Use `regexp.QuoteMeta()` when matching SQL queries to handle PostgreSQL's parameterized queries ($1, $2, etc.).

## Architecture Overview

This is a RESTful Events API built following **Clean Architecture** principles with clear separation between layers.

### Layer Structure

**Domain Layer** (`/domain`)
- Core business entities and error types
- `Event`: Core domain model with ID, Title, Description, timestamps
- `AppError`: Custom error type with HTTP status codes and optional cause chaining
- Contains no external dependencies

**Use Cases Layer** (`/usecases`)
- Business logic and orchestration
- `EventsUsecase` interface defines operations: GetEvents, GetEventById, CreateEvent
- Depends only on domain layer and infrastructure interfaces

**Handlers Layer** (`/handlers`)
- HTTP request/response handling via Gin framework
- DTOs in `/handlers/dtos` for request validation
- `Handler` interface exposes Gin-specific methods
- Error handling through `handleError()` converts AppError to JSON responses

**Infrastructure Layer** (`/infrastructure`)
- External concerns (database, server)
- `/infrastructure/db`: Database interface and PostgreSQL implementation using GORM with raw SQL queries
- `/infrastructure/server`: Server interface and Gin implementation with routing at `/api/v1/events`

### Dependency Flow
```
main.go
  └─> infrastructure/server (Gin)
       └─> handlers
            └─> usecases
                 └─> infrastructure/db
                      └─> domain
```

### Key Patterns

**Interface-Based Design**: Each layer defines interfaces (Database, Server, Handler, EventsUsecase) allowing implementations to be swapped without affecting dependent layers.

**Dependency Injection**: Dependencies flow from `main.go`:
```go
db → usecases → handlers → server
```

**Error Handling**: Domain-level `AppError` propagates through layers, converted to HTTP responses in handlers.

**Route Structure**: All endpoints under `/api/v1/events` prefix:
- `GET /api/v1/events/` - List all events
- `GET /api/v1/events/:id` - Get event by UUID
- `POST /api/v1/events/` - Create event

### Database

Uses PostgreSQL via GORM with raw SQL queries (not ORM methods). Connection initialization is incomplete in `postgresql_db.go` - the `*gorm.DB` instance is nil and needs proper setup.

Database schema:
```sql
CREATE TABLE events (
    id VARCHAR(36) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    start_time TIMESTAMP WITH TIME ZONE,
    end_time TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL
);
```

### Graceful Shutdown

The application implements graceful shutdown with a 5-second timeout, listening for OS interrupt signals (SIGINT, SIGTERM).
