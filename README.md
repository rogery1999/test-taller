# Events API

A RESTful API for managing events built with Go, Gin framework, and GORM.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Running the Server](#running-the-server)
- [API Endpoints](#api-endpoints)
  - [Get All Events](#get-all-events)
  - [Get Event by ID](#get-event-by-id)
  - [Create Event](#create-event)
- [Project Structure](#project-structure)
- [Database Schema](#database-schema)

## Prerequisites

- Go 1.25.5 or higher
- PostgreSQL database

## Installation

1. Clone the repository:

```bash
git clone https://github.com/rogery1999/practice-test.git
cd practice-test
```

2. Install dependencies:

```bash
go mod tidy
```

3. Set up your PostgreSQL database and create the `events` table (see [Database Schema](#database-schema)).

## Running the Server

Start the server with:

```bash
go run main.go
```

The server will start on port `8080`. You can access the API at `http://localhost:8080`.

To stop the server, press `Ctrl+C`. The server supports graceful shutdown with a 5-second timeout.

---

## API Endpoints

Base URL: `http://localhost:8080/api/v1`

### Get All Events

Retrieves a list of all events.

**Endpoint:** `GET /api/v1/events/`

**Response:**

- **Status Code:** `200 OK`
- **Content-Type:** `application/json`

**Example Request:**

```bash
curl -X GET http://localhost:8080/api/v1/events/
```

**Example Response:**

```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Team Meeting",
    "description": "Weekly team sync meeting",
    "start_time": "2025-12-27T10:00:00Z",
    "end_time": "2025-12-27T11:00:00Z",
    "created_at": "2025-12-26T08:00:00Z"
  },
  {
    "id": "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
    "title": "Project Review",
    "description": "Quarterly project review",
    "start_time": "2025-12-28T14:00:00Z",
    "end_time": "2025-12-28T16:00:00Z",
    "created_at": "2025-12-26T09:00:00Z"
  }
]
```

---

### Get Event by ID

Retrieves a specific event by its UUID.

**Endpoint:** `GET /api/v1/events/:id`

**Path Parameters:**

| Parameter | Type   | Required | Description                    |
|-----------|--------|----------|--------------------------------|
| `id`      | string | Yes      | UUID of the event to retrieve  |

**Response:**

- **Status Code:** `200 OK` on success
- **Status Code:** `400 Bad Request` if ID is missing or invalid
- **Status Code:** `404 Not Found` if event does not exist
- **Content-Type:** `application/json`

**Example Request:**

```bash
curl -X GET http://localhost:8080/api/v1/events/550e8400-e29b-41d4-a716-446655440000
```

**Example Response (Success):**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Team Meeting",
  "description": "Weekly team sync meeting",
  "start_time": "2025-12-27T10:00:00Z",
  "end_time": "2025-12-27T11:00:00Z",
  "created_at": "2025-12-26T08:00:00Z"
}
```

**Example Response (Not Found):**

```json
{
  "error": "event not found"
}
```

**Example Response (Invalid ID):**

```json
{
  "error": "invalid id"
}
```

---

### Create Event

Creates a new event.

**Endpoint:** `POST /api/v1/events/`

**Request Body:**

| Field         | Type   | Required | Description                          |
|---------------|--------|----------|--------------------------------------|
| `title`       | string | Yes      | Title of the event                   |
| `description` | string | No       | Description of the event             |
| `start_time`  | string | No       | Start time in ISO 8601 format        |
| `end_time`    | string | No       | End time in ISO 8601 format          |

**Response:**

- **Status Code:** `201 Created` on success
- **Status Code:** `400 Bad Request` if validation fails
- **Content-Type:** `application/json`

**Example Request:**

```bash
curl -X POST http://localhost:8080/api/v1/events/ \
  -H "Content-Type: application/json" \
  -d '{
    "title": "New Year Celebration",
    "description": "Annual company celebration event",
    "start_time": "2025-12-31T20:00:00Z",
    "end_time": "2026-01-01T02:00:00Z"
  }'
```

**Example Response (Success):**

```json
{
  "id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
  "title": "New Year Celebration",
  "description": "Annual company celebration event",
  "start_time": "2025-12-31T20:00:00Z",
  "end_time": "2026-01-01T02:00:00Z",
  "created_at": "2025-12-26T15:30:00Z"
}
```

**Example Request (Minimal - only required fields):**

```bash
curl -X POST http://localhost:8080/api/v1/events/ \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Quick Standup"
  }'
```

**Example Response (Validation Error):**

```json
{
  "error": "title is required"
}
```

---

## Project Structure

```
.
├── domain/
│   ├── app_error.go      # Custom error handling
│   └── event.go          # Event domain model
├── handlers/
│   ├── dtos/
│   │   └── create_event_dto.go  # Data transfer objects
│   ├── create_event.go   # Create event handler
│   ├── get_event_by_id.go # Get event by ID handler
│   ├── get_events.go     # Get all events handler
│   └── handler.go        # Handler interface
├── infrastructure/
│   ├── db/
│   │   ├── db.go             # Database interface
│   │   └── postgresql_db.go  # PostgreSQL implementation
│   └── server/
│       ├── gin_server.go     # Gin server implementation
│       └── server.go         # Server interface
├── usecases/
│   ├── create_event.go       # Create event use case
│   ├── events.go             # Events use case interface
│   ├── get_event_by_id.go    # Get event by ID use case
│   └── get_events.go         # Get all events use case
├── vendor/                   # Vendored dependencies
├── go.mod
├── go.sum
└── main.go                   # Application entry point
```

## Database Schema

Create the `events` table in your PostgreSQL database:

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

---

## Error Responses

All endpoints may return the following error response format:

```json
{
  "error": "Error message description",
  "cause": "Optional underlying error details"
}
```

### Common HTTP Status Codes

| Status Code | Description                                    |
|-------------|------------------------------------------------|
| `200`       | OK - Request successful                        |
| `201`       | Created - Resource created successfully        |
| `400`       | Bad Request - Invalid input or validation error|
| `404`       | Not Found - Resource not found                 |
| `500`       | Internal Server Error - Server-side error      |

---

## License

This project is for practice and testing purposes.

