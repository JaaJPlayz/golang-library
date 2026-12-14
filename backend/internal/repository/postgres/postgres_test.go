package postgres_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"jaajplayz/backend/internal/database"
	"jaajplayz/backend/internal/domain"
	"jaajplayz/backend/internal/repository/postgres"
	"jaajplayz/backend/internal/service"
)

// These tests require a disposable PostgreSQL database. Point
// TEST_DATABASE_URL at one and they will run; otherwise they are skipped.
func setup(t *testing.T) (*pgxpool.Pool, *service.Service) {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping repository integration tests")
	}

	ctx := context.Background()

	pool, err := database.Connect(ctx, databaseURL, 5)
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	if _, err := pool.Exec(
		ctx,
		`TRUNCATE loans, books, authors, members RESTART IDENTITY CASCADE`,
	); err != nil {
		t.Fatalf("truncate tables: %v", err)
	}

	return pool, service.New(postgres.New(pool))
}

func TestRepositoryBookAndLoanLifecycle(t *testing.T) {
	_, svc := setup(t)
	ctx := context.Background()

	author, err := svc.CreateAuthor(ctx, service.CreateAuthorInput{Name: "Ursula K. Le Guin"})
	if err != nil {
		t.Fatalf("create author: %v", err)
	}

	book, err := svc.CreateBook(ctx, service.CreateBookInput{
		Title:         "The Left Hand of Darkness",
		ISBN:          "978-0441478125",
		PublishedYear: 1969,
		TotalCopies:   2,
		AuthorID:      author.ID,
	})
	if err != nil {
		t.Fatalf("create book: %v", err)
	}
	if book.AvailableCopies != 2 || book.TotalCopies != 2 {
		t.Fatalf("copies = %d/%d, want 2/2", book.AvailableCopies, book.TotalCopies)
	}

	fetched, err := svc.GetBook(ctx, book.ID)
	if err != nil {
		t.Fatalf("get book: %v", err)
	}
	if fetched.Author == nil || fetched.Author.Name != author.Name {
		t.Fatalf("book author = %+v, want %q", fetched.Author, author.Name)
	}

	list, total, err := svc.ListBooks(ctx, "left hand", 1, 20)
	if err != nil {
		t.Fatalf("list books: %v", err)
	}
	if total != 1 || len(list) != 1 {
		t.Fatalf("list = %d items (total %d), want 1", len(list), total)
	}

	loan, err := svc.BorrowBook(ctx, book.ID, service.BorrowInput{
		MemberName:  "Ada Lovelace",
		MemberEmail: "Ada@Example.com",
		DueDate:     time.Now().AddDate(0, 0, 14),
	})
	if err != nil {
		t.Fatalf("borrow book: %v", err)
	}
	if loan.MemberEmail != "ada@example.com" {
		t.Fatalf("member email = %q, want normalized email", loan.MemberEmail)
	}

	afterBorrow, err := svc.GetBook(ctx, book.ID)
	if err != nil {
		t.Fatalf("get book after borrow: %v", err)
	}
	if afterBorrow.AvailableCopies != 1 {
		t.Fatalf("available copies = %d, want 1", afterBorrow.AvailableCopies)
	}

	updated, err := svc.UpdateBook(ctx, book.ID, service.UpdateBookInput{
		Title:         book.Title,
		ISBN:          book.ISBN,
		PublishedYear: book.PublishedYear,
		TotalCopies:   5,
		AuthorID:      book.AuthorID,
	})
	if err != nil {
		t.Fatalf("update book: %v", err)
	}
	if updated.TotalCopies != 5 || updated.AvailableCopies != 4 {
		t.Fatalf("updated copies = %d/%d, want 5/4", updated.AvailableCopies, updated.TotalCopies)
	}

	if _, err := svc.ReturnLoan(ctx, loan.ID); err != nil {
		t.Fatalf("return loan: %v", err)
	}

	afterReturn, err := svc.GetBook(ctx, book.ID)
	if err != nil {
		t.Fatalf("get book after return: %v", err)
	}
	if afterReturn.AvailableCopies != 5 {
		t.Fatalf("available copies = %d, want 5", afterReturn.AvailableCopies)
	}

	if _, _, err := svc.ListLoans(ctx, "", "active", 1, 20); err != nil {
		t.Fatalf("list loans: %v", err)
	}
}

func TestRepositoryMemberLifecycle(t *testing.T) {
	_, svc := setup(t)
	ctx := context.Background()

	member, err := svc.CreateMember(ctx, service.CreateMemberInput{
		Name:  "Ada Lovelace",
		Email: "Ada@Example.com",
	})
	if err != nil {
		t.Fatalf("create member: %v", err)
	}
	if member.Email != "ada@example.com" {
		t.Fatalf("email = %q, want normalized email", member.Email)
	}

	if _, err := svc.CreateMember(ctx, service.CreateMemberInput{
		Name:  "Ada Again",
		Email: "ADA@example.com",
	}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate member error = %v, want conflict", err)
	}

	list, total, err := svc.ListMembers(ctx, "lovelace", 1, 20)
	if err != nil {
		t.Fatalf("list members: %v", err)
	}
	if total != 1 || len(list) != 1 {
		t.Fatalf("list = %d members (total %d), want 1", len(list), total)
	}

	phone := "+1 555 0100"
	updated, err := svc.UpdateMember(ctx, member.ID, service.UpdateMemberInput{
		Name:  "Ada Lovelace",
		Email: "ada@example.com",
		Phone: &phone,
	})
	if err != nil {
		t.Fatalf("update member: %v", err)
	}
	if updated.Phone == nil || *updated.Phone != phone {
		t.Fatalf("phone = %v, want %q", updated.Phone, phone)
	}

	if err := svc.DeleteMember(ctx, member.ID); err != nil {
		t.Fatalf("delete member: %v", err)
	}
	if _, err := svc.GetMember(ctx, member.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("get deleted member error = %v, want not found", err)
	}
}
