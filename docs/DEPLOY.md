# Deploy: Render (API + frontend + PostgreSQL) — sem Vercel

Este projeto precisa de um servidor Node.js (Next.js Server Components/Actions) e de
uma API Go com PostgreSQL. GitHub Pages não consegue hospedá-lo.

O caminho mais simples **sem criar conta no Vercel** é subir **tudo no Render**
via blueprint. Alternativas: Railway, Fly.io ou um VPS com `docker compose`.

```text
Browser -> Render (frontend Next.js) -> Render (Go API) -> Render PostgreSQL
```

O navegador nunca acessa o banco de dados.

## 1. Importe o blueprint no Render

1. Faça push deste repositório no GitHub.
2. Acesse [Render Blueprints](https://dashboard.render.com/blueprints) e escolha
   **New Blueprint Instance**.
3. Conecte o repositório `JaaJPlayz/golang-library`.
4. Render lê [`render.yaml`](../render.yaml) e cria:
   - `library-db` — PostgreSQL gerenciado
   - `library-api` — Docker com a API Go
   - `library-frontend` — Docker com o Next.js
5. Aplique o blueprint e aguarde o deploy.

6. Abra o serviço `library-api` no painel do Render e copie a URL pública
   (exemplo: `https://library-api-xxxx.onrender.com`).

7. Abra o serviço `library-frontend` → **Environment** → adicione a variável:

   | Chave | Valor |
   | ----- | ----- |
   | `API_BASE_URL` | `https://library-api-xxxx.onrender.com` |

   Salve e aguarde o redeploy automático do frontend.

## 2. Verifique os serviços

Substitua `<render-service>` pelos nomes gerados pelo Render:

```bash
# API
curl https://library-api-xxxx.onrender.com/healthz
# {"status":"ok"}

# Frontend
curl -I https://library-frontend-xxxx.onrender.com
# HTTP/2 200
```

Opcional: carregue dados de exemplo via Shell do serviço `library-api`:

```bash
go run ./cmd/seed
```

As migrações rodam sozinhas ao iniciar porque `AUTO_MIGRATE=true`.

> Serviços gratuitos do Render hibernam após inatividade; a primeira requisição pode
> demorar alguns segundos. A conexão com o banco é injetada automaticamente como
> `DATABASE_URL`.

## 3. Teste o front-end

Abra a URL do `library-frontend`:

- http://library-frontend-xxxx.onrender.com
- `/books`, `/authors`, `/members`, `/loans`

Tente criar, editar, excluir e fazer empréstimo/devolução.

## Alternativas sem Vercel

| Plataforma | Como publicar |
| ---------- | ------------- |
| **Railway** | Conecte o repo, adicione PostgreSQL, rode `backend/Dockerfile` e `frontend/Dockerfile` como serviços separados. Defina `API_BASE_URL` com a URL do serviço de API. |
| **Fly.io** | `fly launch` em `backend/` e em `frontend/`, anexe banco Postgres, defina `DATABASE_URL` e `API_BASE_URL`. |
| **VPS (Docker)** | `docker compose up --build` sobe PostgreSQL, API e frontend juntos. Veja o [README](../README.md). |

## Notas

- CI (`.github/workflows/ci.yml`) roda testes de backend com PostgreSQL, typecheck/lint/build do frontend e checagem de tipos gerados pelo OpenAPI.
- Backups, escalabilidade e domínios personalizados são configurados nos painéis da plataforma escolhida.
- Não exponha a porta do PostgreSQL publicamente.
