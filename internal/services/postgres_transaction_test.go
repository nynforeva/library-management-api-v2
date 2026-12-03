package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"library-management-api/internal/database"
	"library-management-api/internal/models"
	"library-management-api/internal/repository"
)

func transactionSetup(t *testing.T) (
	context.Context,
	*sql.DB,
	*repository.Repository,
	*PostgresService,
	*models.Book,
	*models.Reader,
	*models.Reader,
) {
	t.Helper()

	if os.Getenv("PGDATABASE") == "" {
		t.Skip("PostgreSQL is not configured")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		20*time.Second,
	)

	t.Cleanup(cancel)

	db, err := database.Open(ctx)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	repo := repository.New(db)
	service := NewPostgresService(repo)

	book, err := service.CreateBook(ctx, models.Book{
		Title:       "Transaction Test",
		Author:      "Test Author",
		Year:        2026,
		Genre:       "Test",
		TotalCopies: 1,
	})

	if err != nil {
		t.Fatal(err)
	}

	readerIDs := make([]int, 0)

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)

		defer cancel()

		_, err := db.ExecContext(
			cleanupCtx,
			"DELETE FROM loans WHERE book_id = $1",
			book.ID,
		)

		if err != nil {
			t.Error(err)
		}

		for _, id := range readerIDs {
			_, err := db.ExecContext(
				cleanupCtx,
				"DELETE FROM readers WHERE id = $1",
				id,
			)

			if err != nil {
				t.Error(err)
			}
		}

		_, err = db.ExecContext(
			cleanupCtx,
			"DELETE FROM books WHERE id = $1",
			book.ID,
		)

		if err != nil {
			t.Error(err)
		}
	})

	createReader := func(number int) *models.Reader {
		reader, err := service.CreateReader(ctx, models.Reader{
			FirstName: "Test",
			LastName:  "Reader",
			Email: fmt.Sprintf(
				"transaction-%d-%d@example.com",
				time.Now().UnixNano(),
				number,
			),
			Age:      21,
			IsActive: true,
		})

		if err != nil {
			t.Fatal(err)
		}

		readerIDs = append(readerIDs, reader.ID)

		return reader
	}

	reader1 := createReader(1)
	reader2 := createReader(2)

	return ctx, db, repo, service, book, reader1, reader2
}

func TestPostgresRollback(t *testing.T) {
	ctx, db, repo, service, book, reader, _ := transactionSetup(t)

	forcedError := errors.New("forced transaction failure")

	err := repo.WithTx(ctx, func(tx *repository.Repository) error {
		current, err := tx.GetBookForUpdate(ctx, book.ID)

		if err != nil {
			return err
		}

		current.AvailableCopies--

		_, err = tx.UpdateBook(ctx, *current)

		if err != nil {
			return err
		}

		now := time.Now()

		_, err = tx.CreateLoan(ctx, models.Loan{
			BookID:     book.ID,
			ReaderID:   reader.ID,
			BorrowedAt: now,
			DueDate:    now.AddDate(0, 0, 14),
		})

		if err != nil {
			return err
		}

		return forcedError
	})

	if !errors.Is(err, forcedError) {
		t.Fatalf("Expected forced error, got %v", err)
	}

	updated, err := service.GetBook(ctx, book.ID)

	if err != nil {
		t.Fatal(err)
	}

	if updated.AvailableCopies != 1 {
		t.Fatal("Rollback failed: available copies changed")
	}

	var count int

	err = db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM loans WHERE book_id = $1",
		book.ID,
	).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("Rollback failed: loan was saved")
	}

	t.Log("ROLLBACK successful: all changes cancelled")
}

func TestPostgresConcurrentBorrow(t *testing.T) {
	ctx, db, _, service, book, reader1, reader2 := transactionSetup(t)

	results := make(chan error, 2)
	start := make(chan struct{})

	go func() {
		<-start
		_, err := service.BorrowBook(ctx, book.ID, reader1.ID)
		results <- err
	}()

	go func() {
		<-start
		_, err := service.BorrowBook(ctx, book.ID, reader2.ID)
		results <- err
	}()

	close(start)

	success := 0
	conflict := 0

	for i := 0; i < 2; i++ {
		err := <-results

		if err == nil {
			success++
			continue
		}

		var apiErr *APIError

		if errors.As(err, &apiErr) &&
			apiErr.Status == 409 &&
			apiErr.Code == "BOOK_NOT_AVAILABLE" {
			conflict++
		}
	}

	if success != 1 || conflict != 1 {
		t.Fatalf(
			"Expected 1 success and 1 conflict, got %d and %d",
			success,
			conflict,
		)
	}

	updated, err := service.GetBook(ctx, book.ID)

	if err != nil {
		t.Fatal(err)
	}

	if updated.AvailableCopies != 0 {
		t.Fatal("Available copies must be 0")
	}

	var count int

	err = db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM loans WHERE book_id = $1 AND is_returned = FALSE",
		book.ID,
	).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatal("Expected exactly one active loan")
	}

	t.Log("Concurrent borrow: 1 success, 1 conflict")
}
