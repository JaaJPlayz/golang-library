package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"jaajplayz/backend/internal/domain"
	"jaajplayz/backend/internal/repository"
)

const memberColumns = `id, name, email, phone, created_at, updated_at`

func scanMember(row pgx.Row) (domain.Member, error) {
	var member domain.Member
	err := row.Scan(
		&member.ID,
		&member.Name,
		&member.Email,
		&member.Phone,
		&member.CreatedAt,
		&member.UpdatedAt,
	)
	return member, err
}

func (r *Repository) ListMembers(
	ctx context.Context,
	filter repository.ListMembersFilter,
) ([]domain.Member, int, error) {
	search := "%" + filter.Search + "%"

	const countQuery = `
		SELECT count(*) FROM members
		WHERE ($1 = '' OR name ILIKE $2 OR email ILIKE $2 OR coalesce(phone, '') ILIKE $2)`

	var total int
	if err := r.db.QueryRow(ctx, countQuery, filter.Search, search).Scan(&total); err != nil {
		return nil, 0, err
	}

	const listQuery = `
		SELECT ` + memberColumns + `
		FROM members
		WHERE ($1 = '' OR name ILIKE $2 OR email ILIKE $2 OR coalesce(phone, '') ILIKE $2)
		ORDER BY name ASC, id ASC
		LIMIT $3 OFFSET $4`

	offset := (filter.Page - 1) * filter.Limit
	rows, err := r.db.Query(ctx, listQuery, filter.Search, search, filter.Limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	members := make([]domain.Member, 0, filter.Limit)
	for rows.Next() {
		member, err := scanMember(rows)
		if err != nil {
			return nil, 0, err
		}
		members = append(members, member)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return members, total, nil
}

func (r *Repository) GetMember(ctx context.Context, id string) (domain.Member, error) {
	const query = `SELECT ` + memberColumns + ` FROM members WHERE id = $1`
	member, err := scanMember(r.db.QueryRow(ctx, query, id))
	if err != nil {
		return domain.Member{}, mapError(err, "Member not found.")
	}
	return member, nil
}

func (r *Repository) CreateMember(
	ctx context.Context,
	params repository.CreateMemberParams,
) (domain.Member, error) {
	const query = `
		INSERT INTO members (name, email, phone)
		VALUES ($1, $2, $3)
		RETURNING ` + memberColumns

	member, err := scanMember(r.db.QueryRow(ctx, query, params.Name, params.Email, params.Phone))
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Member{}, domain.Conflict("A member with this email already exists.")
		}
		return domain.Member{}, mapError(err, "Member not found.")
	}
	return member, nil
}

func (r *Repository) UpdateMember(
	ctx context.Context,
	id string,
	params repository.UpdateMemberParams,
) (domain.Member, error) {
	const query = `
		UPDATE members
		SET name = $2, email = $3, phone = $4, updated_at = now()
		WHERE id = $1
		RETURNING ` + memberColumns

	member, err := scanMember(r.db.QueryRow(
		ctx,
		query,
		id,
		params.Name,
		params.Email,
		params.Phone,
	))
	if err != nil {
		if isUniqueViolation(err) {
			return domain.Member{}, domain.Conflict("A member with this email already exists.")
		}
		return domain.Member{}, mapError(err, "Member not found.")
	}
	return member, nil
}

func (r *Repository) DeleteMember(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM members WHERE id = $1`, id)
	if err != nil {
		return mapError(err, "Member not found.")
	}
	if tag.RowsAffected() == 0 {
		return domain.NotFound("Member not found.")
	}
	return nil
}
