package services

import (
	"context"

	"library-management-api/internal/models"
	"library-management-api/internal/repository"
)

func (s *PostgresService) GetBooks(ctx context.Context) ([]models.Book, error) {
	return s.repo.GetBooks(ctx)
}

func (s *PostgresService) GetBook(ctx context.Context, id int) (*models.Book, error) {
	book, err := s.repo.GetBook(ctx, id)

	return book, notFound(err, "BOOK_NOT_FOUND", "Книга не найдена")
}

func (s *PostgresService) CreateBook(ctx context.Context, book models.Book) (*models.Book, error) {
	if err := ValidateBook(&book); err != nil {
		return nil, err
	}

	return s.repo.CreateBook(ctx, book)
}

func (s *PostgresService) UpdateBook(ctx context.Context, id int, book models.Book) (*models.Book, error) {
	if err := ValidateBook(&book); err != nil {
		return nil, err
	}

	var result *models.Book

	err := s.repo.WithTx(ctx, func(repo *repository.Repository) error {
		oldBook, err := repo.GetBookForUpdate(ctx, id)

		if err != nil {
			return notFound(err, "BOOK_NOT_FOUND", "Книга не найдена")
		}

		borrowed := oldBook.TotalCopies - oldBook.AvailableCopies

		if book.TotalCopies < borrowed {
			return &APIError{
				409,
				"INVALID_COPIES",
				"Количество экземпляров меньше количества выданных книг",
			}
		}

		book.ID = id
		book.AvailableCopies = book.TotalCopies - borrowed

		result, err = repo.UpdateBook(ctx, book)

		return err
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *PostgresService) DeleteBook(ctx context.Context, id int) error {
	return s.repo.WithTx(ctx, func(repo *repository.Repository) error {
		_, err := repo.GetBookForUpdate(ctx, id)

		if err != nil {
			return notFound(err, "BOOK_NOT_FOUND", "Книга не найдена")
		}

		exists, err := repo.HasActiveBookLoans(ctx, id)

		if err != nil {
			return err
		}

		if exists {
			return &APIError{
				409,
				"BOOK_HAS_ACTIVE_LOANS",
				"У книги имеются активные выдачи",
			}
		}

		return repo.DeleteBook(ctx, id)
	})
}

func (s *PostgresService) SearchBooks(
	ctx context.Context,
	title string,
	author string,
	genre string,
	year int,
) ([]models.Book, error) {
	return s.repo.SearchBooks(ctx, title, author, genre, year)
}
