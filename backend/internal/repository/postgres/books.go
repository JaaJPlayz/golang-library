package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"jaajplayz/backend/internal/domain"
	"jaajplayz/backend/internal/repository"
)

const bookColumns = `b.id, b.title, b.isbn, b.published_year, b.total_copies,
	b.available_copies, b.author_id, b.created_at, b.updated_at`

const bookAuthorColumns = `a.id, a.name, a.bio, a.created_at`

const bookWithAuthorColumns = bookColumns + `, ` + bookAuthorColumns

const bookSearchClause = `($1 = '' OR b.title ILIKE $2 OR b.isbn ILIKE $2 OR a.name ILIKE $2)`

func scanBook(row pgx.Row) (domain.Book, error) {
	var book domain.Book
	err := row.Scan(
		&book.ID,
		&book.Title,
		&book.ISBN,
		&book.PublishedYear,
		&book.TotalCopies,
		&book.AvailableCopies,
		&book.AuthorID,
		&book.CreatedAt,
		&book.UpdatedAt,
	)
	return book, err
}

func scanBookWithAuthor(row pgx.Row) (domain.Book, error) {
	var book domain.Book
	var author domain.Author
	err := row.Scan(
		&book.ID,
		&book.Title,
		&book.ISBN,
		&book.PublishedYear,
		&book.TotalCopies,
		&book.AvailableCopies,
		&book.AuthorID,
		&book.CreatedAt,
		&book.UpdatedAt,
		&author.ID,
		&author.Name,
		&author.Bio,
		&author.CreatedAt,
	)
	if err != nil {
		return domain.Book{}, err
	}
	book.Author = &author
	return book, nil
}

func (r *Repository) ListBooks(
	ctx context.Context,
	filter repository.ListBooksFilter,
) ([]domain.Book, int, error) {
	search := "%" + filter.Search + "%"

	const countQuery = `
		SELECT count(*)
		FROM books b
		JOIN authors a ON a.id = b.author_id
		WHERE ` + bookSearchClause

	var total int
	if err := r.db.QueryRow(ctx, countQuery, filter.Search, search).Scan(&total); err != nil {
		return nil, 0, err
	}

	const listQuery = `
		SELECT ` + bookWithAuthorColumns + `
		FROM books b
		JOIN authors a ON a.id = b.author_id
		WHERE ` + bookSearchClause + `
		ORDER BY b.created_at DESC, b.id DESC
		LIMIT $3 OFFSET $4`

	offset := (filter.Page - 1) * filter.Limit
	rows, err := r.db.Query(ctx, listQuery, filter.Search, search, filter.Limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	books := make([]domain.Book, 0, filter.Limit)
	for rows.Next() {
		book, err := scanBookWithAuthor(rows)
		if err != nil {
			return nil, 0, err
		}
		books = append(books, book)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return books, total, nil
}

func (r *Repository) GetBook(ctx context.Context, id string) (domain.Book, error) {
	const query = `
		SELECT ` + bookWithAuthorColumns + `
		FROM books b
		JOIN authors a ON a.id = b.author_id
		WHERE b.id = $1`
	book, err := scanBookWithAuthor(r.db.QueryRow(ctx, query, id))
	if err != nil {
		return domain.Book{}, mapError(err, "Book not found.")
	}
	return book, nil
}

func (r *Repository) GetBookForUpdate(ctx context.Context, id string) (domain.Book, error) {
	const query = `SELECT ` + bookColumns + ` FROM books b WHERE b.id = $1 FOR UPDATE`
	book, err := scanBook(r.db.QueryRow(ctx, query, id))
	if err != nil {
		return domain.Book{}, mapError(err, "Book not found.")
	}
	return book, nil
}

func (r *Repository) CreateBook(
	ctx context.Context,
	params repository.CreateBookParams,
) (domain.Book, error) {
	const query = `
		INSERT INTO books (title, isbn, published_year, total_copies, available_copies, author_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, title, isbn, published_year, total_copies, available_copies,
			author_id, created_at, updated_at`

	book, err := scanBook(r.db.QueryRow(
		ctx,
		query,
		params.Title,
		params.ISBN,
		params.PublishedYear,
		params.TotalCopies,
		params.AvailableCopies,
		params.AuthorID,
	))
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Book{}, domain.Conflict("A book with this ISBN already exists.")
		}
		if isForeignKeyViolation(err) {
			return domain.Book{}, domain.Invalid("The selected author does not exist.")
		}
		return domain.Book{}, mapError(err, "Book not found.")
	}
	return book, nil
}

func (r *Repository) UpdateBook(
	ctx context.Context,
	id string,
	params repository.UpdateBookParams,
) (domain.Book, error) {
	const query = `
		UPDATE books
		SET title = $2,
			isbn = $3,
			published_year = $4,
			total_copies = $5,
			available_copies = $6,
			author_id = $7,
			updated_at = now()
		WHERE id = $1
		RETURNING id, title, isbn, published_year, total_copies, available_copies,
			author_id, created_at, updated_at`

	book, err := scanBook(r.db.QueryRow(
		ctx,
		query,
		id,
		params.Title,
		params.ISBN,
		params.PublishedYear,
		params.TotalCopies,
		params.AvailableCopies,
		params.AuthorID,
	))
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Book{}, domain.Conflict("A book with this ISBN already exists.")
		}
		if isForeignKeyViolation(err) {
			return domain.Book{}, domain.Invalid("The selected author does not exist.")
		}
		return domain.Book{}, mapError(err, "Book not found.")
	}
	return book, nil
}

func (r *Repository) DeleteBook(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM books WHERE id = $1`, id)
	if err != nil {
		if isForeignKeyViolation(err) {
			return domain.Conflict("This book has loan records and cannot be deleted.")
		}
		return mapError(err, "Book not found.")
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("Book not found.")
	}
	return nil
}
