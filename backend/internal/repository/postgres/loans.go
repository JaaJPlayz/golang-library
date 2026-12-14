package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"jaajplayz/backend/internal/domain"
	"jaajplayz/backend/internal/repository"
)

const loanColumns = `l.id, l.book_id, l.member_name, l.member_email,
	l.borrowed_at, l.due_date, l.returned_at`

const loanReturningColumns = `id, book_id, member_name, member_email,
	borrowed_at, due_date, returned_at`

const loanFilterClause = `($1 = '' OR l.member_name ILIKE $2 OR l.member_email ILIKE $2 OR b.title ILIKE $2)
	AND (
		$3 = ''
		OR ($3 = 'active' AND l.returned_at IS NULL AND l.due_date >= CURRENT_DATE)
		OR ($3 = 'overdue' AND l.returned_at IS NULL AND l.due_date < CURRENT_DATE)
		OR ($3 = 'returned' AND l.returned_at IS NOT NULL)
	)`

func scanLoan(row pgx.Row) (domain.Loan, error) {
	var loan domain.Loan
	err := row.Scan(
		&loan.ID,
		&loan.BookID,
		&loan.MemberName,
		&loan.MemberEmail,
		&loan.BorrowedAt,
		&loan.DueDate,
		&loan.ReturnedAt,
	)
	return loan, err
}

func (r *Repository) ListLoans(
	ctx context.Context,
	filter repository.ListLoansFilter,
) ([]domain.Loan, int, error) {
	search := "%" + filter.Search + "%"

	const countQuery = `
		SELECT count(*)
		FROM loans l
		JOIN books b ON b.id = l.book_id
		WHERE ` + loanFilterClause

	var total int
	if err := r.db.QueryRow(
		ctx,
		countQuery,
		filter.Search,
		search,
		filter.Status,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	const listQuery = `
		SELECT ` + loanColumns + `,
			b.id, b.title, b.isbn, b.published_year, b.total_copies,
			b.available_copies, b.author_id, b.created_at, b.updated_at
		FROM loans l
		JOIN books b ON b.id = l.book_id
		WHERE ` + loanFilterClause + `
		ORDER BY l.borrowed_at DESC, l.id DESC
		LIMIT $4 OFFSET $5`

	offset := (filter.Page - 1) * filter.Limit
	rows, err := r.db.Query(ctx, listQuery, filter.Search, search, filter.Status, filter.Limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	loans := make([]domain.Loan, 0, filter.Limit)
	for rows.Next() {
		var loan domain.Loan
		var book domain.Book
		if err := rows.Scan(
			&loan.ID,
			&loan.BookID,
			&loan.MemberName,
			&loan.MemberEmail,
			&loan.BorrowedAt,
			&loan.DueDate,
			&loan.ReturnedAt,
			&book.ID,
			&book.Title,
			&book.ISBN,
			&book.PublishedYear,
			&book.TotalCopies,
			&book.AvailableCopies,
			&book.AuthorID,
			&book.CreatedAt,
			&book.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		loan.Book = &book
		loans = append(loans, loan)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return loans, total, nil
}

func (r *Repository) CreateLoan(
	ctx context.Context,
	params repository.CreateLoanParams,
) (domain.Loan, error) {
	const query = `
		INSERT INTO loans (book_id, member_name, member_email, borrowed_at, due_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + loanReturningColumns

	loan, err := scanLoan(r.db.QueryRow(
		ctx,
		query,
		params.BookID,
		params.MemberName,
		params.MemberEmail,
		params.BorrowedAt,
		params.DueDate,
	))
	if err != nil {
		if isForeignKeyViolation(err) {
			return domain.Loan{}, domain.NotFound("Book not found.")
		}
		return domain.Loan{}, mapError(err, "Book not found.")
	}
	return loan, nil
}

func (r *Repository) GetLoanForUpdate(ctx context.Context, id string) (domain.Loan, error) {
	const query = `
		SELECT ` + loanColumns + `
		FROM loans l
		WHERE l.id = $1
		FOR UPDATE`

	loan, err := scanLoan(r.db.QueryRow(ctx, query, id))
	if err != nil {
		return domain.Loan{}, mapError(err, "Loan not found.")
	}
	return loan, nil
}

func (r *Repository) MarkLoanReturned(
	ctx context.Context,
	id string,
	returnedAt time.Time,
) (domain.Loan, error) {
	const query = `
		UPDATE loans
		SET returned_at = $2
		WHERE id = $1 AND returned_at IS NULL
		RETURNING ` + loanReturningColumns

	loan, err := scanLoan(r.db.QueryRow(ctx, query, id, returnedAt))
	if err != nil {
		return domain.Loan{}, mapError(err, "Loan not found.")
	}
	return loan, nil
}

func (r *Repository) DecrementAvailableCopies(ctx context.Context, bookID string) error {
	const query = `
		UPDATE books
		SET available_copies = available_copies - 1, updated_at = now()
		WHERE id = $1 AND available_copies > 0`

	tag, err := r.db.Exec(ctx, query, bookID)
	if err != nil {
		return mapError(err, "Book not found.")
	}
	if tag.RowsAffected() == 0 {
		return domain.NoCopiesAvailable("No copies are currently available to borrow.")
	}
	return nil
}

func (r *Repository) IncrementAvailableCopies(ctx context.Context, bookID string) error {
	const query = `
		UPDATE books
		SET available_copies = available_copies + 1, updated_at = now()
		WHERE id = $1 AND available_copies < total_copies`

	tag, err := r.db.Exec(ctx, query, bookID)
	if err != nil {
		return mapError(err, "Book not found.")
	}
	if tag.RowsAffected() == 0 {
		return domain.Conflict("All copies are already marked as available.")
	}
	return nil
}
