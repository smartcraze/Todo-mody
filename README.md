# Go Todo API

A Todo REST API built with **Go** as a learning project to understand how production-style Go backend applications are structured.

The project focuses on learning Go fundamentals while building a real backend using PostgreSQL, migrations, HTTP handlers, services, repositories, goroutines, channels, and graceful shutdown.

## Tech Stack

- **Go**
- **Gin** — HTTP web framework
- **PostgreSQL** — Database
- **pgx** — PostgreSQL driver
- **database/sql** — Database abstraction
- **golang-migrate** — Database migrations
- **Makefile** — Development commands

## Project Structure

```text
go-todo/
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   │
│   └── migrate/
│       └── main.go
│
├── internal/
│   ├── config/
│   │   └── config.go
│   │
│   ├── db/
│   │   └── db.go
│   │
│   ├── handler/
│   │   └── todo.go
│   │
│   ├── service/
│   │   └── todo.go
│   │
│   └── repository/
│       └── todo.go
│
├── migrations/
│   ├── 000001_create_todos.up.sql
│   ├── 000001_create_todos.down.sql
│   ├── 000002_create_users.up.sql
│   └── 000002_create_users.down.sql
│
├── .env
├── .gitignore
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Architecture

The application follows a layered architecture:

```text
HTTP Request
     │
     ▼
 Handler
     │
     ▼
 Service
     │
     ▼
 Repository
     │
     ▼
 PostgreSQL
```

### Handler

Responsible for:

- Receiving HTTP requests
- Validating request input
- Calling the service layer
- Returning HTTP responses

### Service

Responsible for:

- Business logic
- Application rules
- Coordinating repository operations

### Repository

Responsible for:

- Database queries
- Reading/writing data
- Keeping SQL/database logic separate from business logic

## Database

PostgreSQL is used as the primary database.

The project intentionally uses `database/sql` with `pgx` instead of an ORM such as GORM.

Example database connection:

```go
db, err := sql.Open("pgx", databaseURL)
```

Connection pooling is configured using:

```go
db.SetMaxOpenConns(10)
db.SetMaxIdleConns(5)
```

## Migrations

Database schema changes are managed using `golang-migrate`.

Each migration contains an **up** and **down** file:

```text
000001_create_todos.up.sql
000001_create_todos.down.sql
```

The `up` migration applies a change:

```sql
CREATE TABLE todos (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    completed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

The `down` migration reverses it:

```sql
DROP TABLE IF EXISTS todos;
```

### Migration Commands

Run all pending migrations:

```bash
make migrate-up
```

Rollback one migration:

```bash
make migrate-down
```

Migration versions are tracked by `golang-migrate` in the PostgreSQL `schema_migrations` table.

## Environment Variables

Create a `.env` file:

```env
DATABASE_URL=postgres://username:password@localhost:5432/todo?sslmode=disable
PORT=:8080
ENV=development
```

Do not commit `.env` to Git.

## Running the Application

Install dependencies:

```bash
go mod tidy
```

Run database migrations:

```bash
make migrate-up
```

Start the API:

```bash
make run
```

The server will be available at:

```text
http://localhost:8080
```

## Makefile

Available commands:

```bash
make run
make migrate-up
make migrate-down
```

Equivalent Go commands:

```bash
go run ./cmd/api
```

```bash
go run ./cmd/migrate up
```

```bash
go run ./cmd/migrate down
```

## API

### Get Todos

```http
GET /todos
```

Example response:

```json
[
  {
    "id": 1,
    "title": "Learn Go",
    "completed": false,
    "created_at": "2026-08-28T10:00:00Z",
    "updated_at": "2026-08-28T10:00:00Z"
  }
]
```

### Create Todo

```http
POST /todos
```

Request:

```json
{
  "title": "Learn Go concurrency"
}
```

### Update Todo

```http
PUT /todos/:id
```

### Delete Todo

```http
DELETE /todos/:id
```

## Go Concepts Covered

This project is primarily a learning project. Topics include:

- Go project structure
- Packages
- Structs
- Interfaces
- Pointers
- Error handling
- Environment configuration
- HTTP servers
- Gin
- REST APIs
- PostgreSQL
- `database/sql`
- pgx
- Connection pooling
- SQL queries
- Database migrations
- Repository pattern
- Service layer
- Handler layer
- Dependency injection
- Goroutines
- Channels
- Context
- Graceful shutdown
- Signals such as `SIGINT` and `SIGTERM`
- Testing
- Integration testing

## Learning Goal

The goal of this project is not just to create a Todo application.

It is to understand how a Go backend is designed from the ground up and learn the reasoning behind separating:

```text
Handler
   ↓
Service
   ↓
Repository
   ↓
Database
```

while gradually introducing production-oriented practices such as connection pooling, migrations, error handling, configuration management, testing, and graceful shutdown.

## Future Improvements

- [ ] Complete CRUD operations
- [ ] Request validation
- [ ] Centralized error handling
- [ ] Graceful shutdown
- [ ] Context propagation
- [ ] Unit tests
- [ ] Integration tests
- [ ] Authentication
- [ ] User-specific todos
- [ ] Docker setup
- [ ] CI/CD
- [ ] Structured logging
- [ ] Metrics and observability
- [ ] API documentation
- [ ] Production deployment

## Purpose

This repository is being built incrementally while learning Go backend development, with an emphasis on understanding **why** each architectural decision is made rather than simply using frameworks or libraries without understanding what happens underneath.
