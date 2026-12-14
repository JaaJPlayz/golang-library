// Command seed inserts a small, idempotent sample dataset for local development.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"jaajplayz/backend/internal/config"
	"jaajplayz/backend/internal/database"
)

const (
	authorLeGuin  = "11111111-1111-4111-8111-111111111111"
	authorButler  = "22222222-2222-4222-8222-222222222222"
	authorBorges  = "33333333-3333-4333-8333-333333333333"
	memberAda     = "44444444-4444-4444-8444-444444444444"
	memberAlan    = "55555555-5555-4555-8555-555555555555"
	bookDarkness  = "66666666-6666-4666-8666-666666666666"
	bookKindred   = "77777777-7777-4777-8777-777777777777"
	bookFicciones = "88888888-8888-4888-8888-888888888888"
	loanActive    = "99999999-9999-4999-8999-999999999999"
	loanOverdue   = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
)

func main() {
	if err := run(); err != nil {
		slog.Error("seed failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}

	if err := seedCatalog(ctx, pool); err != nil {
		return err
	}
	if err := seedLoans(ctx, pool); err != nil {
		return err
	}

	fmt.Println("sample data seeded")
	return nil
}

func seedCatalog(ctx context.Context, pool *pgxpool.Pool) error {
	const authors = `
		INSERT INTO authors (id, name, bio) VALUES
			($1, $2, $3),
			($4, $5, $6),
			($7, $8, $9)
		ON CONFLICT (id) DO NOTHING`

	if _, err := pool.Exec(
		ctx,
		authors,
		authorLeGuin, "Ursula K. Le Guin", "Author of the Earthsea and Hainish cycles.",
		authorButler, "Octavia E. Butler", "Science fiction writer known for Kindred and Parable of the Sower.",
		authorBorges, "Jorge Luis Borges", "Argentine writer of short stories, essays and poetry.",
	); err != nil {
		return fmt.Errorf("seed authors: %w", err)
	}

	const members = `
		INSERT INTO members (id, name, email, phone) VALUES
			($1, $2, $3, $4),
			($5, $6, $7, $8)
		ON CONFLICT DO NOTHING`

	if _, err := pool.Exec(
		ctx,
		members,
		memberAda, "Ada Lovelace", "ada@example.com", "+1 555 0100",
		memberAlan, "Alan Turing", "alan@example.com", nil,
	); err != nil {
		return fmt.Errorf("seed members: %w", err)
	}

	const books = `
		INSERT INTO books (id, title, isbn, published_year, total_copies, available_copies, author_id)
		VALUES
			($1, $2, $3, $4, $5, $5, $6),
			($7, $8, $9, $10, $11, $11, $12),
			($13, $14, $15, $16, $17, $17, $18)
		ON CONFLICT (id) DO NOTHING`

	if _, err := pool.Exec(
		ctx,
		books,
		bookDarkness, "The Left Hand of Darkness", "978-0441478125", 1969, 3, authorLeGuin,
		bookKindred, "Kindred", "978-0807083697", 1979, 2, authorButler,
		bookFicciones, "Ficciones", "978-0802130303", 1944, 1, authorBorges,
	); err != nil {
		return fmt.Errorf("seed books: %w", err)
	}

	return nil
}

func seedLoans(ctx context.Context, pool *pgxpool.Pool) error {
	now := time.Now().UTC()

	loans := []struct {
		id          string
		bookID      string
		memberName  string
		memberEmail string
		borrowedAt  time.Time
		dueDate     time.Time
	}{
		{
			id:          loanActive,
			bookID:      bookDarkness,
			memberName:  "Ada Lovelace",
			memberEmail: "ada@example.com",
			borrowedAt:  now.AddDate(0, 0, -3),
			dueDate:     now.AddDate(0, 0, 4),
		},
		{
			id:          loanOverdue,
			bookID:      bookKindred,
			memberName:  "Alan Turing",
			memberEmail: "alan@example.com",
			borrowedAt:  now.AddDate(0, 0, -21),
			dueDate:     now.AddDate(0, 0, -7),
		},
	}

	for _, loan := range loans {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin loan seed: %w", err)
		}

		tag, err := tx.Exec(
			ctx,
			`INSERT INTO loans (id, book_id, member_name, member_email, borrowed_at, due_date)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 ON CONFLICT (id) DO NOTHING`,
			loan.id,
			loan.bookID,
			loan.memberName,
			loan.memberEmail,
			loan.borrowedAt,
			loan.dueDate,
		)
		if err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("seed loan: %w", err)
		}

		if tag.RowsAffected() == 1 {
			if _, err := tx.Exec(
				ctx,
				`UPDATE books
				 SET available_copies = greatest(available_copies - 1, 0), updated_at = now()
				 WHERE id = $1`,
				loan.bookID,
			); err != nil {
				_ = tx.Rollback(ctx)
				return fmt.Errorf("adjust book availability: %w", err)
			}
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit loan seed: %w", err)
		}
	}

	return nil
}
