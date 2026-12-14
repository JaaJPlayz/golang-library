# Deploy: Vercel (frontend) + Render (API + PostgreSQL)

This project needs a Node.js server (Next.js Server Components/Actions) and a
Go API with PostgreSQL. GitHub Pages cannot host it. The recommended setup is:

- **Frontend:** Vercel (native Next.js hosting)
- **Backend + database:** Render (Docker web service + managed PostgreSQL)
- **Repository:** GitHub (both platforms auto-deploy from `master`)

```text
Browser -> Vercel (Next.js server) -> Render (Go API) -> Render PostgreSQL
```

The browser never calls the database, and the Vercel server is the only public
entry point to the API.

## 1. Deploy the backend on Render

1. Push this repository to GitHub.
2. Open [Render Blueprints](https://dashboard.render.com/blueprints) and choose
   **New Blueprint Instance**.
3. Connect the repository. Render reads [`render.yaml`](../render.yaml) and
   creates:
   - `library-db` — managed PostgreSQL
   - `library-api` — Docker web service built from `backend/Dockerfile`
4. Apply the blueprint and wait for the deploy to finish.
5. Confirm the API is healthy (replace the host with your service URL):

   ```bash
   curl https://library-api-xxxx.onrender.com/healthz
   # {"status":"ok"}
   ```

6. Optional: load sample data from the Render Shell of `library-api`:

   ```bash
   go run ./cmd/seed
   ```

Migrations run automatically on startup because the blueprint sets
`AUTO_MIGRATE=true`.

> Free Render services spin down after inactivity, so the first request may take
> a few seconds. The database connection string is injected automatically as
> `DATABASE_URL`.

## 2. Deploy the frontend on Vercel

1. Open [Vercel New Project](https://vercel.com/new) and import the same
   repository.
2. Configure the project:
   - **Root Directory:** `frontend`
   - **Framework Preset:** Next.js (auto-detected)
3. Add an environment variable:

   | Name           | Value                                        |
   | -------------- | -------------------------------------------- |
   | `API_BASE_URL` | `https://library-api-xxxx.onrender.com`      |

   Use the Render service URL **without** a trailing slash. It is server-only and
   never exposed to the browser.
4. Deploy. After it finishes, open the Vercel URL and test:

   - Dashboard loads counts and seed data
   - Create/edit/delete a book, author or member
   - Borrow and return a copy

5. If you change `API_BASE_URL`, redeploy the Vercel project so the server picks
   up the new value.

## 3. Verify the deployed stack

```bash
# API health
curl https://<render-service>.onrender.com/healthz

# API list
curl https://<render-service>.onrender.com/api/v1/books

# Frontend routes
open https://<vercel-project>.vercel.app
open https://<vercel-project>.vercel.app/members
```

The frontend calls the API from the server, so no CORS configuration is needed.
Keep the Render API public; do not expose the PostgreSQL port publicly.

## Alternative hosts

- **Railway / Fly.io:** deploy `backend/Dockerfile` as a service, attach a
  PostgreSQL database, set `DATABASE_URL` and `AUTO_MIGRATE=true`. Use the
  resulting public URL as Vercel's `API_BASE_URL`.
- **Self-hosted:** `docker compose up --build` runs PostgreSQL, API and frontend
  together; see the main [README](../README.md).

## Notes

- CI (`.github/workflows/ci.yml`) runs backend tests with PostgreSQL, frontend
  typecheck/lint/build and an OpenAPI generated-types freshness check.
- Database backups, scaling and custom domains are configured in the Render and
  Vercel dashboards.
