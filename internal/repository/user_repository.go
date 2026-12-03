package repository

import (
	"context"

	"library-management-api/internal/models"
)

const userFields = `id, username, email, password_hash, role, created_at`

func scanUser(row scanner) (*models.User, error) {
	var user models.User

	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) CreateUser(ctx context.Context, user models.User) (*models.User, error) {
	query := `INSERT INTO users
	(username, email, password_hash, role)
	VALUES ($1, $2, $3, 'USER')
	RETURNING ` + userFields

	return scanUser(r.q.QueryRowContext(
		ctx,
		query,
		user.Username,
		user.Email,
		user.PasswordHash,
	))
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT ` + userFields + `
	FROM users
	WHERE LOWER(email) = LOWER($1)`

	return scanUser(r.q.QueryRowContext(ctx, query, email))
}

func (r *Repository) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	query := `SELECT ` + userFields + `
	FROM users
	WHERE id = $1`

	return scanUser(r.q.QueryRowContext(ctx, query, id))
}
