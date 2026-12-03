package repository

import (
	"context"
	"database/sql"

	"library-management-api/internal/models"
)

const readerFields = `id, first_name, last_name, email, age, is_active`

func scanReader(row scanner) (*models.Reader, error) {
	var reader models.Reader

	err := row.Scan(
		&reader.ID,
		&reader.FirstName,
		&reader.LastName,
		&reader.Email,
		&reader.Age,
		&reader.IsActive,
	)

	if err != nil {
		return nil, err
	}

	return &reader, nil
}

func (r *Repository) GetReaders(ctx context.Context) ([]models.Reader, error) {
	return r.SearchReaders(ctx, "")
}

func (r *Repository) GetReader(ctx context.Context, id int) (*models.Reader, error) {
	query := `SELECT ` + readerFields + `
	FROM readers
	WHERE id = $1 AND deleted_at IS NULL`

	return scanReader(r.q.QueryRowContext(ctx, query, id))
}

func (r *Repository) GetReaderForUpdate(ctx context.Context, id int) (*models.Reader, error) {
	query := `SELECT ` + readerFields + `
	FROM readers
	WHERE id = $1 AND deleted_at IS NULL
	FOR UPDATE`

	return scanReader(r.q.QueryRowContext(ctx, query, id))
}

func (r *Repository) CreateReader(ctx context.Context, reader models.Reader) (*models.Reader, error) {
	query := `INSERT INTO readers
	(first_name, last_name, email, age, is_active)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING ` + readerFields

	return scanReader(r.q.QueryRowContext(
		ctx,
		query,
		reader.FirstName,
		reader.LastName,
		reader.Email,
		reader.Age,
		reader.IsActive,
	))
}

func (r *Repository) UpdateReader(ctx context.Context, reader models.Reader) (*models.Reader, error) {
	query := `UPDATE readers
	SET first_name = $1,
		last_name = $2,
		email = $3,
		age = $4,
		is_active = $5
	WHERE id = $6 AND deleted_at IS NULL
	RETURNING ` + readerFields

	return scanReader(r.q.QueryRowContext(
		ctx,
		query,
		reader.FirstName,
		reader.LastName,
		reader.Email,
		reader.Age,
		reader.IsActive,
		reader.ID,
	))
}

func (r *Repository) EmailExists(ctx context.Context, email string, excludedID int) (bool, error) {
	var exists bool

	query := `SELECT EXISTS (
		SELECT 1 FROM readers
		WHERE LOWER(email) = LOWER($1)
		AND id <> $2
		AND deleted_at IS NULL
	)`

	err := r.q.QueryRowContext(ctx, query, email, excludedID).Scan(&exists)

	return exists, err
}

func (r *Repository) HasActiveReaderLoans(ctx context.Context, id int) (bool, error) {
	var exists bool

	query := `SELECT EXISTS (
		SELECT 1 FROM loans
		WHERE reader_id = $1 AND is_returned = FALSE
	)`

	err := r.q.QueryRowContext(ctx, query, id).Scan(&exists)

	return exists, err
}

func (r *Repository) DeleteReader(ctx context.Context, id int) error {
	result, err := r.q.ExecContext(
		ctx,
		`UPDATE readers
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL`,
		id,
	)

	if err != nil {
		return err
	}

	count, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if count == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *Repository) SearchReaders(ctx context.Context, name string) ([]models.Reader, error) {
	query := `SELECT ` + readerFields + `
	FROM readers
	WHERE deleted_at IS NULL
	AND strpos(
		LOWER(first_name || ' ' || last_name),
		LOWER($1::text)
	) > 0
	ORDER BY id`

	rows, err := r.q.QueryContext(ctx, query, name)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	readers := make([]models.Reader, 0)

	for rows.Next() {
		reader, err := scanReader(rows)

		if err != nil {
			return nil, err
		}

		readers = append(readers, *reader)
	}

	return readers, rows.Err()
}
