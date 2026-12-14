package repository

import (
	"context"
	"time"

	"jaajplayz/backend/internal/domain"
)

// Repository is the persistence boundary used by the service layer.
// WithinTx must provide a Repository scoped to a single SQL transaction.
type Repository interface {
	WithinTx(ctx context.Context, fn func(Repository) error) error

	ListBooks(ctx context.Context, filter ListBooksFilter) ([]domain.Book, int, error)
	GetBook(ctx context.Context, id string) (domain.Book, error)
	GetBookForUpdate(ctx context.Context, id string) (domain.Book, error)
	CreateBook(ctx context.Context, params CreateBookParams) (domain.Book, error)
	UpdateBook(ctx context.Context, id string, params UpdateBookParams) (domain.Book, error)
	DeleteBook(ctx context.Context, id string) error

	ListAuthors(ctx context.Context, filter ListAuthorsFilter) ([]domain.Author, int, error)
	GetAuthor(ctx context.Context, id string) (domain.Author, error)
	CreateAuthor(ctx context.Context, params CreateAuthorParams) (domain.Author, error)
	UpdateAuthor(ctx context.Context, id string, params UpdateAuthorParams) (domain.Author, error)
	DeleteAuthor(ctx context.Context, id string) error

	ListMembers(ctx context.Context, filter ListMembersFilter) ([]domain.Member, int, error)
	GetMember(ctx context.Context, id string) (domain.Member, error)
	CreateMember(ctx context.Context, params CreateMemberParams) (domain.Member, error)
	UpdateMember(ctx context.Context, id string, params UpdateMemberParams) (domain.Member, error)
	DeleteMember(ctx context.Context, id string) error

	ListLoans(ctx context.Context, filter ListLoansFilter) ([]domain.Loan, int, error)
	CreateLoan(ctx context.Context, params CreateLoanParams) (domain.Loan, error)
	GetLoanForUpdate(ctx context.Context, id string) (domain.Loan, error)
	MarkLoanReturned(ctx context.Context, id string, returnedAt time.Time) (domain.Loan, error)
	DecrementAvailableCopies(ctx context.Context, bookID string) error
	IncrementAvailableCopies(ctx context.Context, bookID string) error
}

type ListBooksFilter struct {
	Search string
	Page   int
	Limit  int
}

type CreateBookParams struct {
	Title           string
	ISBN            string
	PublishedYear   int
	TotalCopies     int
	AvailableCopies int
	AuthorID        string
}

type UpdateBookParams struct {
	Title           string
	ISBN            string
	PublishedYear   int
	TotalCopies     int
	AvailableCopies int
	AuthorID        string
}

type ListAuthorsFilter struct {
	Search string
	Page   int
	Limit  int
}

type CreateAuthorParams struct {
	Name string
	Bio  *string
}

type UpdateAuthorParams struct {
	Name string
	Bio  *string
}

type ListMembersFilter struct {
	Search string
	Page   int
	Limit  int
}

type CreateMemberParams struct {
	Name  string
	Email string
	Phone *string
}

type UpdateMemberParams struct {
	Name  string
	Email string
	Phone *string
}

type ListLoansFilter struct {
	Search string
	Status string
	Page   int
	Limit  int
}

type CreateLoanParams struct {
	BookID      string
	MemberName  string
	MemberEmail string
	BorrowedAt  time.Time
	DueDate     time.Time
}
