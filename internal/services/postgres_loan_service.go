package services

import (
	"context"
	"time"

	"library-management-api/internal/models"
	"library-management-api/internal/repository"
)

func (s *PostgresService) GetLoans(ctx context.Context) ([]models.Loan, error) {
	return s.repo.GetLoans(ctx)
}

func (s *PostgresService) GetLoan(ctx context.Context, id int) (*models.Loan, error) {
	loan, err := s.repo.GetLoan(ctx, id)

	return loan, notFound(err, "LOAN_NOT_FOUND", "Выдача не найдена")
}

func (s *PostgresService) CountActiveLoans(ctx context.Context, readerID int) (int, error) {
	return s.repo.CountActiveLoans(ctx, readerID)
}

func (s *PostgresService) BorrowBook(ctx context.Context, bookID, readerID int) (*models.Loan, error) {
	var result *models.Loan

	err := s.repo.WithTx(ctx, func(repo *repository.Repository) error {
		book, err := repo.GetBookForUpdate(ctx, bookID)

		if err != nil {
			return notFound(err, "BOOK_NOT_FOUND", "Книга не найдена")
		}

		reader, err := repo.GetReaderForUpdate(ctx, readerID)

		if err != nil {
			return notFound(err, "READER_NOT_FOUND", "Читатель не найден")
		}

		if !reader.IsActive {
			return &APIError{409, "READER_INACTIVE", "Читатель неактивен"}
		}

		if book.AvailableCopies <= 0 {
			return &APIError{409, "BOOK_NOT_AVAILABLE", "Нет доступных экземпляров книги"}
		}

		count, err := repo.CountActiveLoans(ctx, readerID)

		if err != nil {
			return err
		}

		if count >= MaxActiveLoans {
			return &APIError{409, "LOAN_LIMIT_EXCEEDED", "Превышен лимит активных выдач"}
		}

		DecreaseAvailableCopies(book)

		_, err = repo.UpdateBook(ctx, *book)

		if err != nil {
			return err
		}

		now := time.Now()

		loan := models.Loan{
			BookID:     bookID,
			ReaderID:   readerID,
			BorrowedAt: now,
			DueDate:    now.AddDate(0, 0, LoanPeriodDays),
			IsReturned: false,
		}

		result, err = repo.CreateLoan(ctx, loan)

		return err
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *PostgresService) ReturnBook(ctx context.Context, id int) (*models.Loan, error) {
	var result *models.Loan

	err := s.repo.WithTx(ctx, func(repo *repository.Repository) error {
		loan, err := repo.GetLoanForUpdate(ctx, id)

		if err != nil {
			return notFound(err, "LOAN_NOT_FOUND", "Выдача не найдена")
		}

		if loan.IsReturned {
			return &APIError{409, "ALREADY_RETURNED", "Книга уже возвращена"}
		}

		book, err := repo.GetBookForUpdate(ctx, loan.BookID)

		if err != nil {
			return err
		}

		IncreaseAvailableCopies(book)

		_, err = repo.UpdateBook(ctx, *book)

		if err != nil {
			return err
		}

		result, err = repo.ReturnLoan(ctx, id, time.Now())

		return err
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *PostgresService) GetActiveLoans(ctx context.Context) ([]models.Loan, error) {
	return s.repo.GetActiveLoans(ctx)
}

func (s *PostgresService) GetReaderLoans(ctx context.Context, readerID int) ([]models.Loan, error) {
	_, err := s.repo.GetReader(ctx, readerID)

	if err != nil {
		return nil, notFound(err, "READER_NOT_FOUND", "Читатель не найден")
	}

	return s.repo.GetReaderLoans(ctx, readerID)
}
