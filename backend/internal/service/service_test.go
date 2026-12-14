package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"jaajplayz/backend/internal/domain"
	"jaajplayz/backend/internal/repository"
)

const (
	testBookID   = "550e8400-e29b-41d4-a716-446655440010"
	testAuthorID = "550e8400-e29b-41d4-a716-446655440001"
	testLoanID   = "550e8400-e29b-41d4-a716-446655440020"
)

var fixedNow = time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)

type fakeRepository struct {
	withinTxErr error

	books      []domain.Book
	booksTotal int
	listErr    error
	listFilter repository.ListBooksFilter

	book       domain.Book
	forUpdate  domain.Book
	getBookErr error

	createBookResult domain.Book
	createBookParams repository.CreateBookParams
	createBookErr    error

	updateBookResult domain.Book
	updateBookParams repository.UpdateBookParams
	updateBookErr    error
	updateBookCalled bool

	deleteBookErr error

	authors           []domain.Author
	authorsTotal      int
	createAuthorParam repository.CreateAuthorParams
	createAuthorErr   error
	updateAuthorParam repository.UpdateAuthorParams
	deleteAuthorErr   error

	members            []domain.Member
	membersTotal       int
	createMemberParams repository.CreateMemberParams
	createMemberErr    error
	updateMemberParams repository.UpdateMemberParams
	updateMemberErr    error
	deleteMemberErr    error

	loans        []domain.Loan
	loansTotal   int
	listLoansErr error
	loanFilter   repository.ListLoansFilter

	createdLoanParams repository.CreateLoanParams
	createdLoan       domain.Loan
	createLoanErr     error

	loanForUpdate    domain.Loan
	loanForUpdateErr error

	returnedLoan       domain.Loan
	markReturnedErr    error
	markReturnedCalled bool

	decrementCalled bool
	decrementErr    error
	incrementCalled bool
	incrementErr    error
}

func (f *fakeRepository) WithinTx(_ context.Context, fn func(repository.Repository) error) error {
	if f.withinTxErr != nil {
		return f.withinTxErr
	}
	return fn(f)
}

func (f *fakeRepository) ListBooks(_ context.Context, filter repository.ListBooksFilter) ([]domain.Book, int, error) {
	f.listFilter = filter
	return f.books, f.booksTotal, f.listErr
}

func (f *fakeRepository) GetBook(_ context.Context, _ string) (domain.Book, error) {
	return f.book, f.getBookErr
}

func (f *fakeRepository) GetBookForUpdate(_ context.Context, _ string) (domain.Book, error) {
	return f.forUpdate, f.getBookErr
}

func (f *fakeRepository) CreateBook(_ context.Context, params repository.CreateBookParams) (domain.Book, error) {
	f.createBookParams = params
	return f.createBookResult, f.createBookErr
}

func (f *fakeRepository) UpdateBook(_ context.Context, _ string, params repository.UpdateBookParams) (domain.Book, error) {
	f.updateBookCalled = true
	f.updateBookParams = params
	return f.updateBookResult, f.updateBookErr
}

func (f *fakeRepository) DeleteBook(_ context.Context, _ string) error {
	return f.deleteBookErr
}

func (f *fakeRepository) ListAuthors(_ context.Context, _ repository.ListAuthorsFilter) ([]domain.Author, int, error) {
	return f.authors, f.authorsTotal, nil
}

func (f *fakeRepository) GetAuthor(_ context.Context, _ string) (domain.Author, error) {
	return domain.Author{}, nil
}

func (f *fakeRepository) CreateAuthor(_ context.Context, params repository.CreateAuthorParams) (domain.Author, error) {
	f.createAuthorParam = params
	return domain.Author{}, f.createAuthorErr
}

func (f *fakeRepository) UpdateAuthor(_ context.Context, _ string, params repository.UpdateAuthorParams) (domain.Author, error) {
	f.updateAuthorParam = params
	return domain.Author{}, nil
}

func (f *fakeRepository) DeleteAuthor(_ context.Context, _ string) error {
	return f.deleteAuthorErr
}

func (f *fakeRepository) ListMembers(_ context.Context, _ repository.ListMembersFilter) ([]domain.Member, int, error) {
	return f.members, f.membersTotal, nil
}

func (f *fakeRepository) GetMember(_ context.Context, _ string) (domain.Member, error) {
	return domain.Member{}, nil
}

func (f *fakeRepository) CreateMember(_ context.Context, params repository.CreateMemberParams) (domain.Member, error) {
	f.createMemberParams = params
	return domain.Member{}, f.createMemberErr
}

func (f *fakeRepository) UpdateMember(_ context.Context, _ string, params repository.UpdateMemberParams) (domain.Member, error) {
	f.updateMemberParams = params
	return domain.Member{}, f.updateMemberErr
}

func (f *fakeRepository) DeleteMember(_ context.Context, _ string) error {
	return f.deleteMemberErr
}

func (f *fakeRepository) ListLoans(_ context.Context, filter repository.ListLoansFilter) ([]domain.Loan, int, error) {
	f.loanFilter = filter
	return f.loans, f.loansTotal, f.listLoansErr
}

func (f *fakeRepository) CreateLoan(_ context.Context, params repository.CreateLoanParams) (domain.Loan, error) {
	f.createdLoanParams = params
	return f.createdLoan, f.createLoanErr
}

func (f *fakeRepository) GetLoanForUpdate(_ context.Context, _ string) (domain.Loan, error) {
	return f.loanForUpdate, f.loanForUpdateErr
}

func (f *fakeRepository) MarkLoanReturned(_ context.Context, _ string, _ time.Time) (domain.Loan, error) {
	f.markReturnedCalled = true
	return f.returnedLoan, f.markReturnedErr
}

func (f *fakeRepository) DecrementAvailableCopies(_ context.Context, _ string) error {
	f.decrementCalled = true
	return f.decrementErr
}

func (f *fakeRepository) IncrementAvailableCopies(_ context.Context, _ string) error {
	f.incrementCalled = true
	return f.incrementErr
}

func newTestService(repo repository.Repository) *Service {
	svc := New(repo)
	svc.now = func() time.Time { return fixedNow }
	return svc
}

func TestCreateBook(t *testing.T) {
	t.Parallel()

	valid := CreateBookInput{
		Title:         "The Left Hand of Darkness",
		ISBN:          "978-0441478125",
		PublishedYear: 1969,
		TotalCopies:   3,
		AuthorID:      testAuthorID,
	}

	tests := []struct {
		name      string
		input     CreateBookInput
		wantError error
	}{
		{name: "valid", input: valid},
		{
			name:      "empty title",
			input:     withTitle(valid, "   "),
			wantError: domain.ErrInvalidInput,
		},
		{
			name:      "invalid isbn",
			input:     withISBN(valid, "not-an-isbn"),
			wantError: domain.ErrInvalidInput,
		},
		{
			name:      "year too old",
			input:     withYear(valid, 999),
			wantError: domain.ErrInvalidInput,
		},
		{
			name:      "negative copies",
			input:     withCopies(valid, -1),
			wantError: domain.ErrInvalidInput,
		},
		{
			name:      "invalid author id",
			input:     withAuthor(valid, "not-a-uuid"),
			wantError: domain.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeRepository{
				createBookResult: domain.Book{ID: testBookID},
			}
			svc := newTestService(repo)

			_, err := svc.CreateBook(context.Background(), tt.input)
			if tt.wantError != nil {
				if !errors.Is(err, tt.wantError) {
					t.Fatalf("got error %v, want %v", err, tt.wantError)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if repo.createBookParams.AvailableCopies != tt.input.TotalCopies {
				t.Fatalf(
					"available copies = %d, want %d",
					repo.createBookParams.AvailableCopies,
					tt.input.TotalCopies,
				)
			}
		})
	}
}

func TestUpdateBookAvailability(t *testing.T) {
	t.Parallel()

	base := UpdateBookInput{
		Title:         "The Left Hand of Darkness",
		ISBN:          "978-0441478125",
		PublishedYear: 1969,
		TotalCopies:   5,
		AuthorID:      testAuthorID,
	}

	tests := []struct {
		name          string
		current       domain.Book
		input         UpdateBookInput
		wantError     error
		wantAvailable int
		wantUpdate    bool
	}{
		{
			name:          "keeps checked out copies consistent",
			current:       domain.Book{TotalCopies: 3, AvailableCopies: 1},
			input:         base,
			wantAvailable: 3,
			wantUpdate:    true,
		},
		{
			name:          "rejects reducing below checked out",
			current:       domain.Book{TotalCopies: 3, AvailableCopies: 1},
			input:         withUpdateCopies(base, 1),
			wantError:     domain.ErrInvalidInput,
			wantAvailable: 0,
			wantUpdate:    false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeRepository{
				forUpdate:        tt.current,
				updateBookResult: domain.Book{ID: testBookID},
			}
			svc := newTestService(repo)

			_, err := svc.UpdateBook(context.Background(), testBookID, tt.input)
			if tt.wantError != nil {
				if !errors.Is(err, tt.wantError) {
					t.Fatalf("got error %v, want %v", err, tt.wantError)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if repo.updateBookCalled != tt.wantUpdate {
				t.Fatalf("update called = %v, want %v", repo.updateBookCalled, tt.wantUpdate)
			}
			if tt.wantUpdate && repo.updateBookParams.AvailableCopies != tt.wantAvailable {
				t.Fatalf(
					"available copies = %d, want %d",
					repo.updateBookParams.AvailableCopies,
					tt.wantAvailable,
				)
			}
		})
	}
}

func TestBorrowBook(t *testing.T) {
	t.Parallel()

	validInput := BorrowInput{
		MemberName:  "Ada Lovelace",
		MemberEmail: "ada@example.com",
		DueDate:     fixedNow.AddDate(0, 0, 10),
	}

	tests := []struct {
		name           string
		book           domain.Book
		input          BorrowInput
		wantError      error
		wantDecrement  bool
		wantLoanCreate bool
	}{
		{
			name:           "borrows an available copy",
			book:           domain.Book{ID: testBookID, TotalCopies: 2, AvailableCopies: 1},
			input:          validInput,
			wantDecrement:  true,
			wantLoanCreate: true,
		},
		{
			name:      "rejects when no copies are available",
			book:      domain.Book{ID: testBookID, TotalCopies: 2, AvailableCopies: 0},
			input:     validInput,
			wantError: domain.ErrNoCopiesAvailable,
		},
		{
			name:      "rejects a past due date",
			book:      domain.Book{ID: testBookID, TotalCopies: 2, AvailableCopies: 1},
			input:     withDueDate(validInput, fixedNow.AddDate(0, 0, -1)),
			wantError: domain.ErrInvalidInput,
		},
		{
			name:      "rejects an invalid email",
			book:      domain.Book{ID: testBookID, TotalCopies: 2, AvailableCopies: 1},
			input:     withEmail(validInput, "not-an-email"),
			wantError: domain.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeRepository{
				forUpdate:   tt.book,
				createdLoan: domain.Loan{ID: testLoanID},
			}
			svc := newTestService(repo)

			_, err := svc.BorrowBook(context.Background(), testBookID, tt.input)
			if tt.wantError != nil {
				if !errors.Is(err, tt.wantError) {
					t.Fatalf("got error %v, want %v", err, tt.wantError)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if repo.decrementCalled != tt.wantDecrement {
				t.Fatalf("decrement called = %v, want %v", repo.decrementCalled, tt.wantDecrement)
			}
			if tt.wantLoanCreate {
				if repo.createdLoanParams.BookID != testBookID {
					t.Fatalf("loan book id = %q, want %q", repo.createdLoanParams.BookID, testBookID)
				}
				if !repo.createdLoanParams.BorrowedAt.Equal(fixedNow) {
					t.Fatalf("borrowed at = %v, want %v", repo.createdLoanParams.BorrowedAt, fixedNow)
				}
			}
		})
	}
}

func TestReturnLoan(t *testing.T) {
	t.Parallel()

	returnedAt := fixedNow.Add(-time.Hour)

	tests := []struct {
		name          string
		loan          domain.Loan
		wantError     error
		wantIncrement bool
	}{
		{
			name:          "returns an active loan",
			loan:          domain.Loan{ID: testLoanID, BookID: testBookID},
			wantIncrement: true,
		},
		{
			name:      "rejects an already returned loan",
			loan:      domain.Loan{ID: testLoanID, BookID: testBookID, ReturnedAt: &returnedAt},
			wantError: domain.ErrConflict,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &fakeRepository{
				loanForUpdate: tt.loan,
				returnedLoan:  domain.Loan{ID: testLoanID},
			}
			svc := newTestService(repo)

			_, err := svc.ReturnLoan(context.Background(), testLoanID)
			if tt.wantError != nil {
				if !errors.Is(err, tt.wantError) {
					t.Fatalf("got error %v, want %v", err, tt.wantError)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if repo.incrementCalled != tt.wantIncrement {
				t.Fatalf("increment called = %v, want %v", repo.incrementCalled, tt.wantIncrement)
			}
			if tt.wantError == nil && !repo.markReturnedCalled {
				t.Fatal("expected MarkLoanReturned to be called")
			}
		})
	}
}

func TestCreateAuthorNormalizesBio(t *testing.T) {
	t.Parallel()

	empty := "   "
	repo := &fakeRepository{}
	svc := newTestService(repo)

	if _, err := svc.CreateAuthor(context.Background(), CreateAuthorInput{
		Name: "  Ursula K. Le Guin  ",
		Bio:  &empty,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.createAuthorParam.Name != "Ursula K. Le Guin" {
		t.Fatalf("name = %q, want trimmed name", repo.createAuthorParam.Name)
	}
	if repo.createAuthorParam.Bio != nil {
		t.Fatalf("bio = %q, want nil", *repo.createAuthorParam.Bio)
	}
}

func TestCreateMemberNormalizesFields(t *testing.T) {
	t.Parallel()

	blank := "   "
	repo := &fakeRepository{}
	svc := newTestService(repo)

	if _, err := svc.CreateMember(context.Background(), CreateMemberInput{
		Name:  "  Ada Lovelace  ",
		Email: "  Ada@Example.COM ",
		Phone: &blank,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.createMemberParams.Name != "Ada Lovelace" {
		t.Fatalf("name = %q, want trimmed name", repo.createMemberParams.Name)
	}
	if repo.createMemberParams.Email != "ada@example.com" {
		t.Fatalf("email = %q, want normalized email", repo.createMemberParams.Email)
	}
	if repo.createMemberParams.Phone != nil {
		t.Fatalf("phone = %q, want nil", *repo.createMemberParams.Phone)
	}
}

func TestCreateMemberRejectsInvalidEmail(t *testing.T) {
	t.Parallel()

	svc := newTestService(&fakeRepository{})

	_, err := svc.CreateMember(context.Background(), CreateMemberInput{
		Name:  "Ada Lovelace",
		Email: "not-an-email",
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("got error %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestListBooksNormalizesPagination(t *testing.T) {
	t.Parallel()

	repo := &fakeRepository{}
	svc := newTestService(repo)

	if _, _, err := svc.ListBooks(context.Background(), "  dune  ", 0, 500); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.listFilter.Page != 1 {
		t.Fatalf("page = %d, want 1", repo.listFilter.Page)
	}
	if repo.listFilter.Limit != maxPageSize {
		t.Fatalf("limit = %d, want %d", repo.listFilter.Limit, maxPageSize)
	}
	if repo.listFilter.Search != "dune" {
		t.Fatalf("search = %q, want %q", repo.listFilter.Search, "dune")
	}
}

func TestListLoansRejectsUnknownStatus(t *testing.T) {
	t.Parallel()

	svc := newTestService(&fakeRepository{})

	if _, _, err := svc.ListLoans(context.Background(), "", "lost", 1, 20); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("got error %v, want %v", err, domain.ErrInvalidInput)
	}
}

func withTitle(input CreateBookInput, value string) CreateBookInput {
	input.Title = value
	return input
}

func withISBN(input CreateBookInput, value string) CreateBookInput {
	input.ISBN = value
	return input
}

func withYear(input CreateBookInput, value int) CreateBookInput {
	input.PublishedYear = value
	return input
}

func withCopies(input CreateBookInput, value int) CreateBookInput {
	input.TotalCopies = value
	return input
}

func withAuthor(input CreateBookInput, value string) CreateBookInput {
	input.AuthorID = value
	return input
}

func withUpdateCopies(input UpdateBookInput, value int) UpdateBookInput {
	input.TotalCopies = value
	return input
}

func withDueDate(input BorrowInput, value time.Time) BorrowInput {
	input.DueDate = value
	return input
}

func withEmail(input BorrowInput, value string) BorrowInput {
	input.MemberEmail = value
	return input
}
