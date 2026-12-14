# Library Management — Frontend

Next.js 16 (App Router, Cache Components) frontend for the Go/PostgreSQL
library API. All data access goes through `/api/v1/*`; the frontend never talks
to the database.

## Requirements

- Node.js 20+
- Go API running locally (default `http://localhost:8080`)

## Getting started

```bash
npm install
cp .env.example .env.local
npm run dev
```

Open [http://localhost:3000](http://localhost:3000).

### Environment variables

| Variable       | Default                 | Description                              |
| -------------- | ----------------------- | ---------------------------------------- |
| `API_BASE_URL` | `http://localhost:8080` | Server-side URL of the Go API.           |

`API_BASE_URL` is server-only; it is never bundled into the browser.

## Scripts

- `npm run dev` — start the development server
- `npm run build` — production build
- `npm run start` — run the production build
- `npm run typecheck` — TypeScript, no emit
- `npm run lint` — ESLint

## Features

- **Dashboard** — catalog, author, active-loan and overdue counts; recent loans
  and recent books.
- **Books** — search/pagination, create, edit, delete, detail page, and borrow.
- **Authors** — search/pagination, create, edit, delete.
- **Loans** — filter by active/overdue/returned, search, and return a copy.
- Server Components fetch initial data with `cache: "no-store"`; uncached
  sections stream behind `<Suspense>` under Cache Components.
- Server Actions validate with Zod and call the Go API, then revalidate the
  affected routes.
- Errors follow the API contract and are rendered inline (including a network
  fallback when the Go backend is not running).

## Structure

```text
src/
  app/                 App Router pages (dashboard, books, authors, loans)
  actions/             Server Actions (books, authors, loans)
  components/          UI, feature tables, dialogs and form components
  components/ui/       shadcn/ui primitives
  lib/
    api.ts             Typed HTTP client + ApiError
    schemas.ts         Zod schemas shared by forms and Server Actions
    format.ts          Date/loan-status formatting helpers
  types/api.ts         Types mirroring the Go DTOs
```

## API contract

The frontend expects these endpoints (JSON, RFC3339 timestamps, UUID v4 IDs):

| Method | Path                              |
| ------ | --------------------------------- |
| GET    | `/api/v1/books`                   |
| POST   | `/api/v1/books`                   |
| GET    | `/api/v1/books/{id}`              |
| PUT    | `/api/v1/books/{id}`              |
| DELETE | `/api/v1/books/{id}`              |
| POST   | `/api/v1/books/{id}/borrow`       |
| GET    | `/api/v1/authors` (assumed)       |
| POST   | `/api/v1/authors` (assumed)       |
| GET    | `/api/v1/authors/{id}` (assumed)  |
| PUT    | `/api/v1/authors/{id}` (assumed)  |
| DELETE | `/api/v1/authors/{id}` (assumed)  |
| GET    | `/api/v1/loans` (assumed)         |
| POST   | `/api/v1/loans/{id}/return`       |

List endpoints may return either a bare array or an envelope such as
`{ "data": [...], "total": 10, "page": 1, "limit": 20 }`; both are normalized.

Error responses must match:

```json
{ "error": { "code": "NOT_FOUND", "message": "Book not found" } }
```

> The author and loan-list endpoints are not listed in `.cursor/rules/architecture.mdc`
> but are required by the domain model (Authors CRUD and loan history).
