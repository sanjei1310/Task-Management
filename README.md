# TaskFlow API (`Task-Management`)

A layered REST API for task management built with **Go**, **Gin**, and **SQLite** (`modernc.org/sqlite`, pure Go with no CGO required).

## Project Structure

```text
Task-Management/
├── .github/workflows/ci.yml              # GitHub Actions CI pipeline
├── .gitignore
├── README.md
└── taskflow-api/
    ├── cmd/server/main.go                # Entry point & graceful shutdown
    ├── go.mod
    ├── go.sum
    ├── migrations/
    │   ├── 001_create_tasks.sql          # SQLite schema & indexes
    │   └── embed.go                      # Embedded migration FS
    ├── internal/
    │   ├── config/config.go              # Env var configuration
    │   ├── database/sqlite.go            # SQLite connection & migration runner
    │   ├── handler/
    │   │   ├── router.go                 # Gin router & middleware wiring
    │   │   └── task.go                   # HTTP handlers
    │   ├── middleware/
    │   │   ├── cors.go                   # CORS + OPTIONS preflight
    │   │   ├── logger.go                 # Structured request logging
    │   │   └── request_id.go             # X-Request-ID propagation
    │   ├── model/task.go                 # Domain types, constants & errors
    │   ├── repository/
    │   │   ├── task_repository.go        # Repository interface
    │   │   └── sqlite_task_repository.go # SQLite implementation
    │   └── service/
    │       ├── task_service.go           # Business rules & validation
    │       └── task_service_test.go      # Service unit tests
    └── tests/
        └── api_test.go                   # HTTP integration & persistence tests
```

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | HTTP listen port |
| `DB_PATH` | `./data/taskflow.db` | SQLite file path (or `:memory:`) |
| `GIN_MODE` | `debug` | Gin mode (`debug`, `release`, `test`) |
| `CORS_ALLOWED_ORIGINS` | `*` | Comma-separated allowed origins or `*` |

## API Endpoints

- `GET /` — API welcome metadata
- `GET /api/v1/health` — Service & database health check
- `GET /api/v1/tasks` — List tasks (optional filters: `?status=pending|in_progress|completed`, `?priority=low|medium|high`, `?search=...`)
- `GET /api/v1/tasks/:id` — Get a task by ID
- `POST /api/v1/tasks` — Create a task (`title` required; `status` defaults to `pending`, `priority` defaults to `medium`, `due_date` supports `YYYY-MM-DD` or RFC3339)
- `PUT /api/v1/tasks/:id` — Full update of a task
- `PATCH /api/v1/tasks/:id` — Partial update of a task
- `DELETE /api/v1/tasks/:id` — Delete a task

## Running Locally & Manual Testing

Start the server from `taskflow-api/`:

```powershell
cd taskflow-api
go run ./cmd/server
```

Run automated tests:

```powershell
cd taskflow-api
go test -v ./...
```
