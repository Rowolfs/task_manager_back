# Building Task Manager API

A Go backend prototype for construction projects and defect tracking, using PostgreSQL and JSON HTTP endpoints.

## Stack and routes

Go 1.24.6+, `net/http`, PostgreSQL 16, `lib/pq`, `golang-migrate`, dotenv and JWT.

- `/auth/login` — account lookup and token generation.
- `/projects` — project operations.
- `/defects` — defect operations.

## Run locally

Create a root `.env` with your development configuration:

```dotenv
DB_HOST=localhost
DB_PORT=5432
DB_USER=taskmanager
DB_PASSWORD=replace-with-a-local-password
DB_NAME=buildtask_manager_db
JWT_SECRET=replace-with-a-long-random-value
```

```sh
docker compose up -d db
go mod download
go run .
```

Wait until PostgreSQL accepts connections before starting Go. Startup applies the migrations in `db/migrations/`; the HTTP server listens on port 8080. Compose starts the database only.

## Layout

- `handlers/` — request handlers.
- `db/` — connection, migrations and repository operations.
- `models/` — users, projects and defects.
- `utils/jwt.go` — token generation.

## Prototype limitations

The login handler compares stored passwords directly, and the registered API routes do not have a JWT-verification middleware. Do not expose this prototype as an authenticated production service. The Flutter [Task_manager](https://github.com/Rowolfs/Task_manager) repository is related, but its current data stores are local rather than integrated with this API.
