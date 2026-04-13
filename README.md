# Taskflow Backend

![Architecture Diagram](./assets/architecture.png)

![Taskflow Screenshot](./assets/taskflow-screenshot.png)

## Overview

This project is a backend service for managing users, projects, and tasks with authentication and role-based access control.

Features: 
- User authentication (JWT via cookies)
- Project management (CRUD)
- Task management with filtering
- Offset-based pagination
- Role-based authorization (owner, assignee, creator)
- Database migrations & seed data
- Fully Dockerized setup

Tech stack:

- Go 1.25
- Gin for HTTP routing
- PostgreSQL 15
- Docker Compose for local development
- `golang-migrate` for schema migrations
- Bruno collection stored in [`Taskflow/`](./Taskflow)

This submission is backend-only, so there is no browser UI. Once the stack is running, the API is available at `http://localhost:8090`.

## Architecture Decisions

The codebase is structured by feature area inside [`backend/internal`](./backend/internal): `auth`, `projects`, `tasks`, `middleware`, `db`, `routes`, and shared `utils`. I chose this layout to keep handlers and request types close to the domain they belong to, while still keeping the entrypoint in [`backend/cmd/main.go`](./backend/cmd/main.go) very small.

I used PostgreSQL plus SQL from the standard library instead of introducing an ORM. That kept the project lightweight and made the data model explicit, but the tradeoff is more manual query handling and less compile-time safety around scans and query composition.

I also kept authentication simple by using JWTs in an HTTP-only cookie and a small auth middleware layer. That makes the local setup easy to understand, but it intentionally leaves out production concerns such as refresh tokens, configurable secrets, structured logging, request validation middleware, and stronger configuration management.

Things I intentionally left out:

- Automatic migration execution on startup, to avoid surprising schema changes during container boot.
- A service/repository abstraction layer, because the codebase is still small enough that direct handlers plus SQL are easy to follow.
- Automated tests, which would be the next investment for confidence and regression protection.

## Running Locally

Assumption: the reviewer has Docker installed and nothing else.

```bash
git clone https://github.com/nikhil822/taskflow-NikhilKumarSahu.git
cd taskflow-NikhilKumarSahu/backend
docker compose up -d db
docker compose run --rm migrate up
docker compose exec db psql -U postgres -d taskflow -f /seed/seed.sql
docker compose up --build api
```

What this does:

- Starts PostgreSQL on `localhost:5432`
- Runs all migrations
- Seeds a demo user, one project, and three tasks
- Starts the API on `http://localhost:8090`

To test the API, import the Bruno collection from [`Taskflow/`](./Taskflow) and set the base URL to `http://localhost:8090`.

## Running Migrations

Migrations do not run automatically on startup. Run these commands from the `backend` directory:

Apply all migrations:

```bash
docker compose up -d db
docker compose run --rm migrate up
```

Rollback the latest migration:

```bash
docker compose run --rm migrate down 1
```

## Test Credentials

Seeded credentials for immediate login:

- Email: `test@example.com`
- Password: `password`

Reseed the database if needed:

```bash
docker compose exec db psql -U postgres -d taskflow -f /seed/seed.sql
```

## API Reference

Bruno collection:

- [`Taskflow/opencollection.yml`](./Taskflow/opencollection.yml)
- Authentication requests in [`Taskflow/Authentication`](./Taskflow/Authentication)
- Project requests in [`Taskflow/Projects`](./Taskflow/Projects)
- Task requests in [`Taskflow/Tasks`](./Taskflow/Tasks)
- Health check request in [`Taskflow/Health check.yml`](./Taskflow/Health%20check.yml)

Available endpoints:

- `GET /health`
- `POST /auth/register`
- `POST /auth/login`
- `POST /projects`
- `GET /projects`
- `GET /projects/:id`
- `PATCH /projects/:id`
- `DELETE /projects/:id`
- `POST /projects/:id/tasks`
- `GET /projects/:id/tasks`
- `PATCH /tasks/:id`
- `DELETE /tasks/:id`

Notes for authenticated endpoints:

- Login sets a `token` cookie.
- All project and task endpoints require authentication.
- In Bruno, send the cookie returned by `/auth/login` with subsequent requests.

Example login request:

```http
POST /auth/login
Content-Type: application/json

{
  "email": "test@example.com",
  "password": "password123"
}
```

Example login response:

```json
{
  "message": "Login successful"
}
```

## What I'd Do With More Time

The biggest shortcut here was keeping the implementation intentionally lean. With more time, I would add automated tests for auth, authorization, and task filtering, because those are the areas most likely to regress.

I would also improve a few production-readiness gaps: cookie settings into environment variables, tighten request validation and error handling, and add a better startup flow so the API can optionally wait for the database and run migrations more smoothly.

On the product side, I would add cursor based pagination, richer task filtering, project membership rules beyond owner-or-assignee access, and a frontend client so reviewers could exercise the system in a browser instead of only through Bruno.
