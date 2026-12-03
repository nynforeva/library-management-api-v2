package services

import (
	"database/sql"
	"errors"

	"library-management-api/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
)

type PostgresService struct {
	repo *repository.Repository
}

func NewPostgresService(repo *repository.Repository) *PostgresService {
	return &PostgresService{repo: repo}
}

func notFound(err error, code, message string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return &APIError{404, code, message}
	}

	return err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
