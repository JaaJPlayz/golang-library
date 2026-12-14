# Library Management

A full-stack library management application with a Go REST API, PostgreSQL, and a
Next.js 16 frontend. It supports full CRUD for books, authors and members, book
borrowing/returning, loan history, availability tracking, and a dashboard.

- **Backend:** Go, `net/http` + chi, pgx v5, PostgreSQL
- **Frontend:** Next.js 16 (App Router, Cache Components), TypeScript, Tailwind
  CSS, shadcn/UI
- **Contracts:** OpenAPI 3.1 + generated TypeScript types, REST JSON under
  `/api/v1`, UUID v4 IDs, RFC3339 UTC timestamps

## Repository layout

```text
.
├── backend/
│   ├── cmd/
│   │   ├── api/              Application entrypoint (config, DB, server, shutdown)
│   │   ├── migrate/          Applies embedded SQL migrations
│   │   └── seed/             Inserts idempotent sample data
│   ├── internal/
│   │   ├── config/           Environment configuration
│   │   ├── database/         pgx pool + embedded migrations
│   │   ├── domain/           Entities and typed domain errors
│   │   ├── handler/          HTTP routing, middleware, validation, JSON errors
│   │   ├── repository/       Persistence interface, PostgreSQL implementation, integration tests
│   │   └── service/          Business rules and table-driven tests
│   ├── openapi.yaml          OpenAPI 3.1 contract
│   └── go.mod
├── frontend/
│   ├── src/app/              App Router pages (dashboard, books, authors, members, loans)
│   ├── src/actions/          Server Actions calling the Go API
│   ├── src/lib/              API client, Zod schemas, formatters
│   └── src/types/
│       ├── api.ts            Friendly aliases over the generated schema types
│       └── generated.ts      Generated from backend/openapi.yaml
├── .github/workflows/ci.yml  Backend + frontend CI
├── docker-compose.yml        PostgreSQL + API + frontend
├── Makefile                  Common development commands
├── AGENTS.md
└── .cursor/rules/
```

The backend follows a strict `handler → service → repository` flow. The
frontend never accesses PostgreSQL; it only talks to the API.

## Prerequisites

- Go 1.25+
- Node.js 20+
- PostgreSQL 14+

## Quick start

### 1. Database

```bash
createdb library
```

Set the connection string (or copy `backend/.env.example` and export the values):

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/library?sslmode=disable"
```

Apply migrations and optionally seed sample data:

```bash
cd backend
go run ./cmd/migrate
go run ./cmd/seed       # optional: sample authors, books, members and loans
```

> Prefer containers? `docker compose up --build` starts PostgreSQL, the API and
> the frontend in one command. `make help` lists the equivalent local targets.

### 2. Backend

```bash
cd backend
go run ./cmd/api
```

The API listens on `http://localhost:8080`. Check it with:

```bash
curl http://localhost:8080/healthz
```

### 3. Frontend

```bash
cd frontend
npm install
cp .env.example .env.local   # API_BASE_URL defaults to http://localhost:8080
npm run dev
```

Open [http://localhost:3000](http://localhost:3000).

## Configuration

### Backend environment variables

| Variable                   | Default                                                              | Description                          |
| -------------------------- | -------------------------------------------------------------------- | ------------------------------------ |
| `DATABASE_URL`             | `postgres://postgres:postgres@localhost:5432/library?sslmode=disable` | PostgreSQL connection string         |
| `PORT`                     | `8080`                                                               | HTTP port                            |
| `LOG_LEVEL`                | `info`                                                               | `debug`, `info`, `warn`, `error`     |
| `DB_MAX_CONNS`             | `10`                                                                 | pgx pool size                        |
| `AUTO_MIGRATE`             | `false`                                                              | Apply migrations on API startup      |
| `SHUTDOWN_TIMEOUT_SECONDS` | `10`                                                                 | Graceful shutdown timeout            |

### Frontend environment variables

| Variable       | Default                 | Description                    |
| -------------- | ----------------------- | ------------------------------ |
| `API_BASE_URL` | `http://localhost:8080` | Server-side URL of the Go API  |

## API

All endpoints return JSON. Lists return:

```json
{
  "data": [],
  "total": 0,
  "page": 1,
  "limit": 20
}
```

### Books

| Method | Path                            | Description                                  |
| ------ | ------------------------------- | -------------------------------------------- |
| GET    | `/api/v1/books`                 | List books (`?search=&page=&limit=`)         |
| POST   | `/api/v1/books`                 | Create a book                                |
| GET    | `/api/v1/books/{id}`            | Get a book                                   |
| PUT    | `/api/v1/books/{id}`            | Update a book                                |
| DELETE | `/api/v1/books/{id}`            | Delete a book                                |
| POST   | `/api/v1/books/{id}/borrow`     | Borrow a copy                                |

Create/update body:

```json
{
  "title": "The Left Hand of Darkness",
  "isbn": "978-0441478125",
  "published_year": 1969,
  "total_copies": 3,
  "author_id": "550e8400-e29b-41d4-a716-446655440001"
}
```

Borrow body:

```json
{
  "member_name": "Ada Lovelace",
  "member_email": "ada@example.com",
  "due_date": "2026-12-28"
}
```

### Authors

| Method | Path                    | Description                            |
| ------ | ----------------------- | -------------------------------------- |
| GET    | `/api/v1/authors`       | List authors (`?search=&page=&limit=`) |
| POST   | `/api/v1/authors`       | Create an author                       |
| GET    | `/api/v1/authors/{id}`  | Get an author                          |
| PUT    | `/api/v1/authors/{id}`  | Update an author                       |
| DELETE | `/api/v1/authors/{id}`  | Delete an author                       |

Body:

```json
{
  "name": "Ursula K. Le Guin",
  "bio": "Author of speculative fiction."
}
```

### Loans

| Method | Path                       | Description                                            |
| ------ | -------------------------- | ------------------------------------------------------ |
| GET    | `/api/v1/loans`            | List loans (`?search=&status=&page=&limit=`)           |
| POST   | `/api/v1/loans/{id}/return`| Return a borrowed copy                                 |

`status` accepts `active`, `overdue`, or `returned`. Loan responses include a
nested `book` object.

### Members

| Method | Path                    | Description                            |
| ------ | ----------------------- | -------------------------------------- |
| GET    | `/api/v1/members`       | List members (`?search=&page=&limit=`) |
| POST   | `/api/v1/members`       | Create a member                        |
| GET    | `/api/v1/members/{id}`  | Get a member                           |
| PUT    | `/api/v1/members/{id}`  | Update a member                        |
| DELETE | `/api/v1/members/{id}`  | Delete a member                        |

Body:

```json
{
  "name": "Ada Lovelace",
  "email": "ada@example.com",
  "phone": "+1 555 0100"
}
```

Member emails are unique (case-insensitive). Loans keep their own
`member_name`/`member_email` snapshot so circulation history survives member
edits or deletions.

> The full contract, including request/response schemas and error responses, is
> in [`backend/openapi.yaml`](backend/openapi.yaml). Run
> `cd frontend && npm run generate:api-types` after changing it.

### Health

| Method | Path        | Description                                  |
| ------ | ----------- | -------------------------------------------- |
| GET    | `/healthz`  | Liveness + database ping (`503` when offline) |

## Error format

Every API error uses the same envelope:

```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "Book not found."
  }
}
```

| Domain error                  | HTTP | Code                   |
| ----------------------------- | ---- | ---------------------- |
| `domain.ErrInvalidInput`      | 400  | `INVALID_INPUT`        |
| `domain.ErrNotFound`          | 404  | `NOT_FOUND`            |
| `domain.ErrConflict`          | 409  | `CONFLICT`             |
| `domain.ErrNoCopiesAvailable` | 422  | `NO_COPIES_AVAILABLE`  |
| unexpected                    | 500  | `INTERNAL_ERROR`       |

Unknown routes return `NOT_FOUND`; unsupported methods return
`METHOD_NOT_ALLOWED`.

## Business rules

- Borrowing and returning run inside a PostgreSQL transaction so the loan row
  and `books.available_copies` change atomically.
- `available_copies` can never drop below `0` or exceed `total_copies`, enforced
  in both service logic and SQL `CHECK` constraints.
- Updating `total_copies` preserves the number of checked-out copies. For
  example, with 3 total and 1 available (2 on loan), setting total to 5 results
  in 3 available. Setting total below 2 is rejected.
- Books and authors with loan/book history cannot be deleted (foreign-key
  conflict).
- Member emails must be valid and unique; phone numbers are optional.
- Due dates must be in the future; emails and ISBN-10/ISBN-13 values are
  validated.

> **Members and loans:** members are a standalone directory. Borrowing still
> accepts `member_name`/`member_email` and stores a snapshot on the loan, so loan
> history is independent of later member changes.

## Commands

### Backend

```bash
cd backend
go run ./cmd/api            # start the API
go run ./cmd/migrate        # apply migrations
go run ./cmd/seed           # insert sample data
go test ./...               # run all tests
go vet ./...                # static checks
go build ./...              # compile all packages
```

### Frontend

```bash
cd frontend
npm run dev                 # start the dev server
npm run build               # production build
npm run start               # run the production build
npm run typecheck           # tsc --noEmit
npm run lint                # ESLint
npm run generate:api-types  # regenerate types from backend/openapi.yaml
```

### Make / Docker

```bash
make help                   # list commands
make db-up                  # start PostgreSQL only
make migrate && make seed
make api                    # run the API
make web                    # run the frontend
make check                  # gofmt/vet/tests + typecheck/lint
make compose-up             # full stack in Docker
make compose-down
```

## Tests

Service tests use table-driven cases and a fake repository, covering validation,
availability updates, borrowing, returning, pagination, and error mapping.
Handler tests cover JSON error envelopes, routing, and request validation.
Repository integration tests exercise real PostgreSQL queries and transactions
when `TEST_DATABASE_URL` points at a disposable database (they are skipped
otherwise).

```bash
cd backend && go test ./...

# include repository integration tests
cd backend && \
  TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/library_test?sslmode=disable" \
  go test ./...
```

CI runs backend formatting, vet and tests (with a PostgreSQL service) plus the
frontend typecheck, generated-type sync check, lint and production build.

## Deployment notes

The recommended production setup is **Vercel** for the frontend and **Render**
for the Go API and PostgreSQL. See [`docs/DEPLOY.md`](docs/DEPLOY.md) for the
step-by-step guide and the included [`render.yaml`](render.yaml) blueprint.

GitHub Pages is not supported because it cannot run the Next.js server, Server
Actions or the Go API.

- Set `DATABASE_URL` to a production PostgreSQL instance with TLS enabled
  (`sslmode=require` or stricter).
- Run `go run ./cmd/migrate` (or set `AUTO_MIGRATE=true`) before starting the
  API.
- Run the frontend with `API_BASE_URL` pointing at the API; expose only the
  Next.js server, not the database.
- The included Dockerfiles build a static Go binary and a Next.js standalone
  server; `docker-compose.yml` wires them to PostgreSQL.
- Use `LOG_LEVEL=info` and structured JSON logs from `log/slog` in production.
