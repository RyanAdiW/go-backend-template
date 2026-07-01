# Go Backend Template

A general-purpose Go backend starter using Echo, PostgreSQL, Bun, golang-migrate, slog, validator, and a modular monolith layout with hexagonal architecture.

## Requirements

- Go 1.25+
- PostgreSQL
- Docker and Docker Compose
- `migrate` CLI for database migrations

## Local Development

Copy the example environment file and adjust values if needed:

```sh
cp .env.example .env
```

Start PostgreSQL:

```sh
docker compose up postgres
```

Run migrations:

```sh
make migrate-up
```

Run the API:

```sh
make run
```

Health check:

```sh
curl http://localhost:8080/health
```

## Commands

```sh
make run
make test
make fmt
make tidy
make docker-up
make docker-down
make migrate-up
make migrate-down
make migrate-create name=create_items_table
```

## Architecture

Code is organized by feature under `internal/modules`. Each module follows this dependency direction:

```txt
adapter -> application -> domain
```

- `domain` contains entities and repository ports.
- `application` contains use cases and business logic.
- `adapter/http` contains Echo handlers and route registration.
- `adapter/postgres` contains Bun models and repository implementations.

Shared infrastructure and helper packages live under `internal/shared`.

## Example Module

The starter `example` module exposes:

- `POST /api/v1/examples`
- `GET /api/v1/examples/:id`
- `GET /api/v1/examples`

It is intentionally generic. Use it as a reference when creating real modules.

## Creating a Module

Run:

```sh
scripts/create-module.sh <module-name>
```

Then follow the `example` module structure and wire the new module in `internal/app/app.go`.
