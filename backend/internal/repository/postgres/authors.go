package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"jaajplayz/backend/internal/domain"
	"jaajplayz/backend/internal/repository"
)

const authorColumns = `id, name, bio, created_at`

func scanAuthor(row pgx.Row) (domain.Author, error) {
	var author domain.Author
	err := row.Scan(&author.ID, &author.Name, &author.Bio, &author.CreatedAt)
	return author, err
}

func (r *Repository) ListAuthors(
	ctx context.Context,
	filter repository.ListAuthorsFilter,
) ([]domain.Author, int, error) {
	search := "%" + filter.Search + "%"

	const countQuery = `
		SELECT count(*) FROM authors
		WHERE ($1 = '' OR name ILIKE $2 OR coalesce(bio, '') ILIKE $2)`

	var total int
	if err := r.db.QueryRow(ctx, countQuery, filter.Search, search).Scan(&total); err != nil {
		return nil, 0, err
	}

	const listQuery = `
		SELECT ` + authorColumns + `
		FROM authors
		WHERE ($1 = '' OR name ILIKE $2 OR coalesce(bio, '') ILIKE $2)
		ORDER BY name ASC, id ASC
		LIMIT $3 OFFSET $4`

	offset := (filter.Page - 1) * filter.Limit
	rows, err := r.db.Query(ctx, listQuery, filter.Search, search, filter.Limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	authors := make([]domain.Author, 0, filter.Limit)
	for rows.Next() {
		author, err := scanAuthor(rows)
		if err != nil {
			return nil, 0, err
		}
		authors = append(authors, author)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return authors, total, nil
}

func (r *Repository) GetAuthor(ctx context.Context, id string) (domain.Author, error) {
	const query = `SELECT ` + authorColumns + ` FROM authors WHERE id = $1`
	author, err := scanAuthor(r.db.QueryRow(ctx, query, id))
	if err != nil {
		return domain.Author{}, mapError(err, "Author not found.")
	}
	return author, nil
}

func (r *Repository) CreateAuthor(
	ctx context.Context,
	params repository.CreateAuthorParams,
) (domain.Author, error) {
	const query = `
		INSERT INTO authors (name, bio)
		VALUES ($1, $2)
		RETURNING ` + authorColumns

	author, err := scanAuthor(r.db.QueryRow(ctx, query, params.Name, params.Bio))
	if err != nil {
		return domain.Author{}, mapError(err, "Author not found.")
	}
	return author, nil
}

func (r *Repository) UpdateAuthor(
	ctx context.Context,
	id string,
	params repository.UpdateAuthorParams,
) (domain.Author, error) {
	const query = `
		UPDATE authors
		SET name = $2, bio = $3
		WHERE id = $1
		RETURNING ` + authorColumns

	author, err := scanAuthor(r.db.QueryRow(ctx, query, id, params.Name, params.Bio))
	if err != nil {
		return domain.Author{}, mapError(err, "Author not found.")
	}
	return author, nil
}

func (r *Repository) DeleteAuthor(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM authors WHERE id = $1`, id)
	if err != nil {
		if isForeignKeyViolation(err) {
			return domain.Conflict("This author still has books and cannot be deleted.")
		}
		return mapError(err, "Author not found.")
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("Author not found.")
	}
	return nil
}
