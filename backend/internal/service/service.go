package service

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"

	"jaajplayz/backend/internal/domain"
	"jaajplayz/backend/internal/repository"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
	maxTitleLength  = 255
	maxNameLength   = 255
	maxBioLength    = 2000
	maxEmailLength  = 255
	maxPhoneLength  = 32
)

type Service struct {
	repo repository.Repository
	now  func() time.Time
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

type CreateBookInput struct {
	Title         string
	ISBN          string
	PublishedYear int
	TotalCopies   int
	AuthorID      string
}

type UpdateBookInput struct {
	Title         string
	ISBN          string
	PublishedYear int
	TotalCopies   int
	AuthorID      string
}

type CreateAuthorInput struct {
	Name string
	Bio  *string
}

type UpdateAuthorInput struct {
	Name string
	Bio  *string
}

type CreateMemberInput struct {
	Name  string
	Email string
	Phone *string
}

type UpdateMemberInput struct {
	Name  string
	Email string
	Phone *string
}

type BorrowInput struct {
	MemberName  string
	MemberEmail string
	DueDate     time.Time
}

func (s *Service) ListBooks(
	ctx context.Context,
	search string,
	page int,
	limit int,
) ([]domain.Book, int, error) {
	page, limit = normalizePagination(page, limit)
	return s.repo.ListBooks(ctx, repository.ListBooksFilter{
		Search: strings.TrimSpace(search),
		Page:   page,
		Limit:  limit,
	})
}

func (s *Service) GetBook(ctx context.Context, id string) (domain.Book, error) {
	if err := validateID(id, "Book"); err != nil {
		return domain.Book{}, err
	}
	return s.repo.GetBook(ctx, id)
}

func (s *Service) CreateBook(ctx context.Context, input CreateBookInput) (domain.Book, error) {
	params, err := normalizeBook(input.Title, input.ISBN, input.PublishedYear, input.TotalCopies, input.AuthorID)
	if err != nil {
		return domain.Book{}, err
	}

	return s.repo.CreateBook(ctx, repository.CreateBookParams{
		Title:           params.title,
		ISBN:            params.isbn,
		PublishedYear:   params.publishedYear,
		TotalCopies:     params.totalCopies,
		AvailableCopies: params.totalCopies,
		AuthorID:        params.authorID,
	})
}

func (s *Service) UpdateBook(
	ctx context.Context,
	id string,
	input UpdateBookInput,
) (domain.Book, error) {
	if err := validateID(id, "Book"); err != nil {
		return domain.Book{}, err
	}

	params, err := normalizeBook(input.Title, input.ISBN, input.PublishedYear, input.TotalCopies, input.AuthorID)
	if err != nil {
		return domain.Book{}, err
	}

	var updated domain.Book
	err = s.repo.WithinTx(ctx, func(tx repository.Repository) error {
		current, err := tx.GetBookForUpdate(ctx, id)
		if err != nil {
			return err
		}

		checkedOut := current.TotalCopies - current.AvailableCopies
		if params.totalCopies < checkedOut {
			return domain.Invalid(fmt.Sprintf(
				"%d copies are currently on loan, so total copies cannot be lower than %d.",
				checkedOut,
				checkedOut,
			))
		}

		updated, err = tx.UpdateBook(ctx, id, repository.UpdateBookParams{
			Title:           params.title,
			ISBN:            params.isbn,
			PublishedYear:   params.publishedYear,
			TotalCopies:     params.totalCopies,
			AvailableCopies: params.totalCopies - checkedOut,
			AuthorID:        params.authorID,
		})
		return err
	})
	if err != nil {
		return domain.Book{}, err
	}

	return updated, nil
}

func (s *Service) DeleteBook(ctx context.Context, id string) error {
	if err := validateID(id, "Book"); err != nil {
		return err
	}
	return s.repo.DeleteBook(ctx, id)
}

func (s *Service) ListAuthors(
	ctx context.Context,
	search string,
	page int,
	limit int,
) ([]domain.Author, int, error) {
	page, limit = normalizePagination(page, limit)
	return s.repo.ListAuthors(ctx, repository.ListAuthorsFilter{
		Search: strings.TrimSpace(search),
		Page:   page,
		Limit:  limit,
	})
}

func (s *Service) GetAuthor(ctx context.Context, id string) (domain.Author, error) {
	if err := validateID(id, "Author"); err != nil {
		return domain.Author{}, err
	}
	return s.repo.GetAuthor(ctx, id)
}

func (s *Service) CreateAuthor(ctx context.Context, input CreateAuthorInput) (domain.Author, error) {
	name, err := normalizeName(input.Name)
	if err != nil {
		return domain.Author{}, err
	}
	bio, err := normalizeBio(input.Bio)
	if err != nil {
		return domain.Author{}, err
	}

	return s.repo.CreateAuthor(ctx, repository.CreateAuthorParams{
		Name: name,
		Bio:  bio,
	})
}

func (s *Service) UpdateAuthor(
	ctx context.Context,
	id string,
	input UpdateAuthorInput,
) (domain.Author, error) {
	if err := validateID(id, "Author"); err != nil {
		return domain.Author{}, err
	}

	name, err := normalizeName(input.Name)
	if err != nil {
		return domain.Author{}, err
	}
	bio, err := normalizeBio(input.Bio)
	if err != nil {
		return domain.Author{}, err
	}

	return s.repo.UpdateAuthor(ctx, id, repository.UpdateAuthorParams{
		Name: name,
		Bio:  bio,
	})
}

func (s *Service) DeleteAuthor(ctx context.Context, id string) error {
	if err := validateID(id, "Author"); err != nil {
		return err
	}
	return s.repo.DeleteAuthor(ctx, id)
}

func (s *Service) ListMembers(
	ctx context.Context,
	search string,
	page int,
	limit int,
) ([]domain.Member, int, error) {
	page, limit = normalizePagination(page, limit)
	return s.repo.ListMembers(ctx, repository.ListMembersFilter{
		Search: strings.TrimSpace(search),
		Page:   page,
		Limit:  limit,
	})
}

func (s *Service) GetMember(ctx context.Context, id string) (domain.Member, error) {
	if err := validateID(id, "Member"); err != nil {
		return domain.Member{}, err
	}
	return s.repo.GetMember(ctx, id)
}

func (s *Service) CreateMember(ctx context.Context, input CreateMemberInput) (domain.Member, error) {
	params, err := normalizeMember(input.Name, input.Email, input.Phone)
	if err != nil {
		return domain.Member{}, err
	}

	return s.repo.CreateMember(ctx, repository.CreateMemberParams{
		Name:  params.name,
		Email: params.email,
		Phone: params.phone,
	})
}

func (s *Service) UpdateMember(
	ctx context.Context,
	id string,
	input UpdateMemberInput,
) (domain.Member, error) {
	if err := validateID(id, "Member"); err != nil {
		return domain.Member{}, err
	}

	params, err := normalizeMember(input.Name, input.Email, input.Phone)
	if err != nil {
		return domain.Member{}, err
	}

	return s.repo.UpdateMember(ctx, id, repository.UpdateMemberParams{
		Name:  params.name,
		Email: params.email,
		Phone: params.phone,
	})
}

func (s *Service) DeleteMember(ctx context.Context, id string) error {
	if err := validateID(id, "Member"); err != nil {
		return err
	}
	return s.repo.DeleteMember(ctx, id)
}

func (s *Service) ListLoans(
	ctx context.Context,
	search string,
	status string,
	page int,
	limit int,
) ([]domain.Loan, int, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	switch status {
	case "", "active", "overdue", "returned":
	default:
		return nil, 0, domain.Invalid("status must be one of: active, overdue, returned.")
	}

	page, limit = normalizePagination(page, limit)
	return s.repo.ListLoans(ctx, repository.ListLoansFilter{
		Search: strings.TrimSpace(search),
		Status: status,
		Page:   page,
		Limit:  limit,
	})
}

func (s *Service) BorrowBook(
	ctx context.Context,
	bookID string,
	input BorrowInput,
) (domain.Loan, error) {
	if err := validateID(bookID, "Book"); err != nil {
		return domain.Loan{}, err
	}

	memberName := strings.TrimSpace(input.MemberName)
	if memberName == "" {
		return domain.Loan{}, domain.Invalid("Member name is required.")
	}
	if len(memberName) > maxNameLength {
		return domain.Loan{}, domain.Invalid(fmt.Sprintf("Member name must be at most %d characters.", maxNameLength))
	}

	memberEmail, err := normalizeEmail(input.MemberEmail)
	if err != nil {
		return domain.Loan{}, err
	}

	due := dateOnly(input.DueDate)
	today := dateOnly(s.now())
	if !due.After(today) {
		return domain.Loan{}, domain.Invalid("Due date must be in the future.")
	}

	var loan domain.Loan
	err = s.repo.WithinTx(ctx, func(tx repository.Repository) error {
		book, err := tx.GetBookForUpdate(ctx, bookID)
		if err != nil {
			return err
		}
		if book.AvailableCopies <= 0 {
			return domain.NoCopiesAvailable("No copies are currently available to borrow.")
		}

		if err := tx.DecrementAvailableCopies(ctx, bookID); err != nil {
			return err
		}

		loan, err = tx.CreateLoan(ctx, repository.CreateLoanParams{
			BookID:      bookID,
			MemberName:  memberName,
			MemberEmail: memberEmail,
			BorrowedAt:  s.now().UTC(),
			DueDate:     due,
		})
		return err
	})
	if err != nil {
		return domain.Loan{}, err
	}

	return loan, nil
}

func (s *Service) ReturnLoan(ctx context.Context, loanID string) (domain.Loan, error) {
	if err := validateID(loanID, "Loan"); err != nil {
		return domain.Loan{}, err
	}

	var loan domain.Loan
	err := s.repo.WithinTx(ctx, func(tx repository.Repository) error {
		current, err := tx.GetLoanForUpdate(ctx, loanID)
		if err != nil {
			return err
		}
		if current.ReturnedAt != nil {
			return domain.Conflict("This book has already been returned.")
		}

		loan, err = tx.MarkLoanReturned(ctx, loanID, s.now().UTC())
		if err != nil {
			return err
		}

		return tx.IncrementAvailableCopies(ctx, current.BookID)
	})
	if err != nil {
		return domain.Loan{}, err
	}

	return loan, nil
}

type normalizedMember struct {
	name  string
	email string
	phone *string
}

func normalizeMember(name, email string, phone *string) (normalizedMember, error) {
	normalizedName, err := normalizeName(name)
	if err != nil {
		return normalizedMember{}, err
	}

	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return normalizedMember{}, err
	}

	normalizedPhone, err := normalizePhone(phone)
	if err != nil {
		return normalizedMember{}, err
	}

	return normalizedMember{
		name:  normalizedName,
		email: normalizedEmail,
		phone: normalizedPhone,
	}, nil
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return "", domain.Invalid("Email is required.")
	}
	if len(email) > maxEmailLength {
		return "", domain.Invalid(fmt.Sprintf("Email must be at most %d characters.", maxEmailLength))
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", domain.Invalid("Email must be a valid email address.")
	}
	return email, nil
}

func normalizePhone(phone *string) (*string, error) {
	if phone == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*phone)
	if trimmed == "" {
		return nil, nil
	}
	if len(trimmed) > maxPhoneLength {
		return nil, domain.Invalid(fmt.Sprintf("Phone must be at most %d characters.", maxPhoneLength))
	}
	return &trimmed, nil
}

func normalizePagination(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = defaultPageSize
	}
	if limit > maxPageSize {
		limit = maxPageSize
	}
	return page, limit
}

type normalizedBook struct {
	title         string
	isbn          string
	publishedYear int
	totalCopies   int
	authorID      string
}

func normalizeBook(
	title string,
	isbn string,
	publishedYear int,
	totalCopies int,
	authorID string,
) (normalizedBook, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return normalizedBook{}, domain.Invalid("Title is required.")
	}
	if len(title) > maxTitleLength {
		return normalizedBook{}, domain.Invalid(fmt.Sprintf("Title must be at most %d characters.", maxTitleLength))
	}

	isbn = strings.TrimSpace(isbn)
	if !validISBN(isbn) {
		return normalizedBook{}, domain.Invalid("ISBN must be a valid ISBN-10 or ISBN-13.")
	}

	currentYear := time.Now().UTC().Year()
	if publishedYear < 1000 || publishedYear > currentYear+1 {
		return normalizedBook{}, domain.Invalid(fmt.Sprintf("Published year must be between 1000 and %d.", currentYear+1))
	}

	if totalCopies < 0 {
		return normalizedBook{}, domain.Invalid("Total copies cannot be negative.")
	}

	if _, err := uuid.Parse(authorID); err != nil {
		return normalizedBook{}, domain.Invalid("Author id must be a valid UUID.")
	}

	return normalizedBook{
		title:         title,
		isbn:          isbn,
		publishedYear: publishedYear,
		totalCopies:   totalCopies,
		authorID:      authorID,
	}, nil
}

func validISBN(value string) bool {
	normalized := strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(value))
	switch len(normalized) {
	case 10:
		for i, char := range normalized {
			if i == 9 && char == 'X' {
				continue
			}
			if char < '0' || char > '9' {
				return false
			}
		}
		return true
	case 13:
		for _, char := range normalized {
			if char < '0' || char > '9' {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", domain.Invalid("Name is required.")
	}
	if len(name) > maxNameLength {
		return "", domain.Invalid(fmt.Sprintf("Name must be at most %d characters.", maxNameLength))
	}
	return name, nil
}

func normalizeBio(bio *string) (*string, error) {
	if bio == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*bio)
	if trimmed == "" {
		return nil, nil
	}
	if len(trimmed) > maxBioLength {
		return nil, domain.Invalid(fmt.Sprintf("Bio must be at most %d characters.", maxBioLength))
	}
	return &trimmed, nil
}

func validateID(id string, entity string) error {
	if _, err := uuid.Parse(id); err != nil {
		return domain.Invalid(entity + " id must be a valid UUID.")
	}
	return nil
}

func dateOnly(value time.Time) time.Time {
	year, month, day := value.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
