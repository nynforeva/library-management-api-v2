package repository

import (
	"context"
	"database/sql"

	"library-management-api/internal/models"
)

const bookFields = `id, title, author, year, genre,
total_copies, available_copies`

type scanner interface {
	Scan(...any) error
}

func scanBook(row scanner) (*models.Book, error) {
	var book models.Book

	err := row.Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.Year,
		&book.Genre,
		&book.TotalCopies,
		&book.AvailableCopies,
	)

	if err != nil {
		return nil, err
	}

	return &book, nil
}

func (r *Repository) GetBooks(ctx context.Context) ([]models.Book, error) {
	return r.SearchBooks(ctx, "", "", "", 0)
}

func (r *Repository) GetBook(ctx context.Context, id int) (*models.Book, error) {
	query := `SELECT ` + bookFields + `
	FROM books
	WHERE id = $1 AND deleted_at IS NULL`

	return scanBook(r.q.QueryRowContext(ctx, query, id))
}

func (r *Repository) GetBookForUpdate(ctx context.Context, id int) (*models.Book, error) {
	query := `SELECT ` + bookFields + `
	FROM books
	WHERE id = $1 AND deleted_at IS NULL
	FOR UPDATE`

	return scanBook(r.q.QueryRowContext(ctx, query, id))
}

func (r *Repository) CreateBook(ctx context.Context, book models.Book) (*models.Book, error) {
	query := `INSERT INTO books
	(title, author, year, genre, total_copies, available_copies)
	VALUES ($1, $2, $3, $4, $5, $5)
	RETURNING ` + bookFields

	return scanBook(r.q.QueryRowContext(
		ctx,
		query,
		book.Title,
		book.Author,
		book.Year,
		book.Genre,
		book.TotalCopies,
	))
}

func (r *Repository) UpdateBook(ctx context.Context, book models.Book) (*models.Book, error) {
	query := `UPDATE books
	SET title = $1,
		author = $2,
		year = $3,
		genre = $4,
		total_copies = $5,
		available_copies = $6
	WHERE id = $7 AND deleted_at IS NULL
	RETURNING ` + bookFields

	return scanBook(r.q.QueryRowContext(
		ctx,
		query,
		book.Title,
		book.Author,
		book.Year,
		book.Genre,
		book.TotalCopies,
		book.AvailableCopies,
		book.ID,
	))
}

func (r *Repository) HasActiveBookLoans(ctx context.Context, id int) (bool, error) {
	var exists bool

	query := `SELECT EXISTS (
		SELECT 1 FROM loans
		WHERE book_id = $1 AND is_returned = FALSE
	)`

	err := r.q.QueryRowContext(ctx, query, id).Scan(&exists)

	return exists, err
}

func (r *Repository) DeleteBook(ctx context.Context, id int) error {
	result, err := r.q.ExecContext(ctx,
		`UPDATE books
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL`, id)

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

func (r *Repository) SearchBooks(
	ctx context.Context,
	title string,
	author string,
	genre string,
	year int,
) ([]models.Book, error) {
	query := `SELECT ` + bookFields + `
	FROM books
	WHERE deleted_at IS NULL
	AND strpos(LOWER(title), LOWER($1::text)) > 0
	AND strpos(LOWER(author), LOWER($2::text)) > 0
	AND ($3::text = '' OR LOWER(genre) = LOWER($3))
	AND ($4 = 0 OR year = $4)
	ORDER BY id`

	rows, err := r.q.QueryContext(
		ctx, query, title, author, genre, year,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	books := make([]models.Book, 0)

	for rows.Next() {
		book, err := scanBook(rows)

		if err != nil {
			return nil, err
		}

		books = append(books, *book)
	}

	return books, rows.Err()
}
