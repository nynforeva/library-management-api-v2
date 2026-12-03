package services

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"library-management-api/internal/database"
	"library-management-api/internal/models"
	"library-management-api/internal/repository"
)

func TestPostgresBorrowReturn(t *testing.T) {
	if os.Getenv("PGDATABASE") == "" {
		t.Skip("PostgreSQL is not configured")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := database.Open(ctx)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	service := NewPostgresService(repository.New(db))

	book, err := service.CreateBook(ctx, models.Book{
		Title:       "Тестовая книга",
		Author:      "Тестовый автор",
		Year:        2026,
		Genre:       "Роман",
		TotalCopies: 1,
	})

	if err != nil {
		t.Fatal(err)
	}

	readerID := 0

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()

		if _, err := db.ExecContext(cleanupCtx,
			"DELETE FROM loans WHERE book_id = $1", book.ID); err != nil {
			t.Error(err)
		}

		if readerID != 0 {
			if _, err := db.ExecContext(cleanupCtx,
				"DELETE FROM readers WHERE id = $1", readerID); err != nil {
				t.Error(err)
			}
		}

		if _, err := db.ExecContext(cleanupCtx,
			"DELETE FROM books WHERE id = $1", book.ID); err != nil {
			t.Error(err)
		}
	})

	reader, err := service.CreateReader(ctx, models.Reader{
		FirstName: "Алиса",
		LastName:  "Тестовая",
		Email:     fmt.Sprintf("loan-%d@example.com", time.Now().UnixNano()),
		Age:       21,
		IsActive:  true,
	})

	if err != nil {
		t.Fatal(err)
	}

	readerID = reader.ID

	loan, err := service.BorrowBook(ctx, book.ID, reader.ID)

	if err != nil {
		t.Fatal(err)
	}

	updated, err := service.GetBook(ctx, book.ID)

	if err != nil {
		t.Fatal(err)
	}

	if updated.AvailableCopies != 0 {
		t.Fatal("Available copies must be 0")
	}

	_, err = service.BorrowBook(ctx, book.ID, reader.ID)

	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "BOOK_NOT_AVAILABLE" {
		t.Fatalf("Expected BOOK_NOT_AVAILABLE, got %v", err)
	}

	count, err := service.CountActiveLoans(ctx, reader.ID)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatal("Expected exactly one active loan")
	}

	returned, err := service.ReturnBook(ctx, loan.ID)

	if err != nil {
		t.Fatal(err)
	}

	if !returned.IsReturned || returned.ReturnedAt == nil {
		t.Fatal("Loan must be returned")
	}

	updated, err = service.GetBook(ctx, book.ID)

	if err != nil {
		t.Fatal(err)
	}

	if updated.AvailableCopies != 1 {
		t.Fatal("Available copies must be 1")
	}

	_, err = service.ReturnBook(ctx, loan.ID)

	if apiErr, ok := err.(*APIError); !ok || apiErr.Code != "ALREADY_RETURNED" {
		t.Fatalf("Expected ALREADY_RETURNED, got %v", err)
	}

	t.Log("PostgreSQL borrow and return: OK")
}
