package repository

import (
	"context"
	"time"

	"library-management-api/internal/models"
)

const loanFields = `id, book_id, reader_id, borrowed_at,
due_date, returned_at, is_returned`

func scanLoan(row scanner) (*models.Loan, error) {
	var loan models.Loan

	err := row.Scan(
		&loan.ID,
		&loan.BookID,
		&loan.ReaderID,
		&loan.BorrowedAt,
		&loan.DueDate,
		&loan.ReturnedAt,
		&loan.IsReturned,
	)

	if err != nil {
		return nil, err
	}

	return &loan, nil
}

func scanLoans(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]models.Loan, error) {
	loans := make([]models.Loan, 0)

	for rows.Next() {
		loan, err := scanLoan(rows)

		if err != nil {
			return nil, err
		}

		loans = append(loans, *loan)
	}

	return loans, rows.Err()
}

func (r *Repository) GetLoans(ctx context.Context) ([]models.Loan, error) {
	query := `SELECT ` + loanFields + `
	FROM loans
	ORDER BY id`

	rows, err := r.q.QueryContext(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return scanLoans(rows)
}

func (r *Repository) GetLoan(ctx context.Context, id int) (*models.Loan, error) {
	query := `SELECT ` + loanFields + `
	FROM loans
	WHERE id = $1`

	return scanLoan(r.q.QueryRowContext(ctx, query, id))
}

func (r *Repository) GetLoanForUpdate(ctx context.Context, id int) (*models.Loan, error) {
	query := `SELECT ` + loanFields + `
	FROM loans
	WHERE id = $1
	FOR UPDATE`

	return scanLoan(r.q.QueryRowContext(ctx, query, id))
}

func (r *Repository) CountActiveLoans(ctx context.Context, readerID int) (int, error) {
	var count int

	query := `SELECT COUNT(*)
	FROM loans
	WHERE reader_id = $1
	AND is_returned = FALSE`

	err := r.q.QueryRowContext(ctx, query, readerID).Scan(&count)

	return count, err
}

func (r *Repository) CreateLoan(ctx context.Context, loan models.Loan) (*models.Loan, error) {
	query := `INSERT INTO loans
	(book_id, reader_id, borrowed_at, due_date, is_returned)
	VALUES ($1, $2, $3, $4, FALSE)
	RETURNING ` + loanFields

	return scanLoan(r.q.QueryRowContext(
		ctx,
		query,
		loan.BookID,
		loan.ReaderID,
		loan.BorrowedAt,
		loan.DueDate,
	))
}

func (r *Repository) ReturnLoan(ctx context.Context, id int, returnedAt time.Time) (*models.Loan, error) {
	query := `UPDATE loans
	SET is_returned = TRUE,
		returned_at = $1
	WHERE id = $2 AND is_returned = FALSE
	RETURNING ` + loanFields

	return scanLoan(r.q.QueryRowContext(
		ctx,
		query,
		returnedAt,
		id,
	))
}

func (r *Repository) GetActiveLoans(ctx context.Context) ([]models.Loan, error) {
	query := `SELECT ` + loanFields + `
	FROM loans
	WHERE is_returned = FALSE
	ORDER BY id`

	rows, err := r.q.QueryContext(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return scanLoans(rows)
}

func (r *Repository) GetReaderLoans(ctx context.Context, readerID int) ([]models.Loan, error) {
	query := `SELECT ` + loanFields + `
	FROM loans
	WHERE reader_id = $1
	ORDER BY id`

	rows, err := r.q.QueryContext(ctx, query, readerID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return scanLoans(rows)
}
