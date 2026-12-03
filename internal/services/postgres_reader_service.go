package services

import (
	"context"
	"strings"

	"library-management-api/internal/models"
	"library-management-api/internal/repository"
)

func (s *PostgresService) GetReaders(ctx context.Context) ([]models.Reader, error) {
	return s.repo.GetReaders(ctx)
}

func (s *PostgresService) GetReader(ctx context.Context, id int) (*models.Reader, error) {
	reader, err := s.repo.GetReader(ctx, id)

	return reader, notFound(err, "READER_NOT_FOUND", "Читатель не найден")
}

func (s *PostgresService) CreateReader(ctx context.Context, reader models.Reader) (*models.Reader, error) {
	if err := ValidateReader(&reader); err != nil {
		return nil, err
	}

	result, err := s.repo.CreateReader(ctx, reader)

	if isUniqueViolation(err) {
		return nil, &APIError{
			409,
			"EMAIL_ALREADY_EXISTS",
			"Email уже зарегистрирован",
		}
	}

	return result, err
}

func (s *PostgresService) UpdateReader(ctx context.Context, id int, reader models.Reader) (*models.Reader, error) {
	if err := ValidateReader(&reader); err != nil {
		return nil, err
	}

	var result *models.Reader

	err := s.repo.WithTx(ctx, func(repo *repository.Repository) error {
		_, err := repo.GetReaderForUpdate(ctx, id)

		if err != nil {
			return notFound(err, "READER_NOT_FOUND", "Читатель не найден")
		}

		reader.ID = id

		result, err = repo.UpdateReader(ctx, reader)

		if isUniqueViolation(err) {
			return &APIError{
				409,
				"EMAIL_ALREADY_EXISTS",
				"Email уже зарегистрирован",
			}
		}

		return err
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *PostgresService) DeleteReader(ctx context.Context, id int) error {
	return s.repo.WithTx(ctx, func(repo *repository.Repository) error {
		_, err := repo.GetReaderForUpdate(ctx, id)

		if err != nil {
			return notFound(err, "READER_NOT_FOUND", "Читатель не найден")
		}

		exists, err := repo.HasActiveReaderLoans(ctx, id)

		if err != nil {
			return err
		}

		if exists {
			return &APIError{
				409,
				"READER_HAS_ACTIVE_LOANS",
				"У читателя имеются активные выдачи",
			}
		}

		return repo.DeleteReader(ctx, id)
	})
}

func (s *PostgresService) SearchReaders(ctx context.Context, name string) ([]models.Reader, error) {
	return s.repo.SearchReaders(ctx, strings.TrimSpace(name))
}
