# Project Context: Library Management CRUD

## Overview

A full-stack Library Management System supporting full CRUD operations for Books, Authors, and Members, plus book borrowing/returning workflows.

- Frontend: Next.js 15+ (App Router), TypeScript, Tailwind CSS, Shadcn/UI (./frontend)

- Backend: Go 1.23+, net/http (stdlib router) or go-chi/chi, sqlc or pgx, PostgreSQL (./backend)

## Core Domain Model

- Book: id (UUID), title, isbn (unique), published_year, total_copies, available_copies, author_id, created_at, updated_at

- Author: id (UUID), name, bio, created_at

- Loan: id (UUID), book_id, member_name, member_email, borrowed_at, due_date, returned_at (nullable)

## Global Rules for AI Agents

1. Strict Separation: Never import backend code into frontend or vice versa. Communicate strictly over REST JSON APIs (/api/v1/...).

2. Contract First: Whenever modifying a Go response struct, immediately update the corresponding TypeScript interface in frontend/src/types/api.ts.

3. Validation: Validate inputs on both sides—Zod schemas in Next.js and struct/request validation in Go.

4. Error Format: All Go API errors must return JSON matching:

   { "error": { "code": "NOT_FOUND", "message": "Book not found" } }

5. No Magic: Prefer explicit error handling in Go (if err != nil) and explicit TypeScript types (no any).

## Common Commands

- Start Backend: cd backend && go run ./cmd/api

- Test Backend: cd backend && go test ./...

- Start Frontend: cd frontend && npm run dev

- Typecheck Frontend: cd frontend && npm run typecheck
