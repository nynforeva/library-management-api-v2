package services

import (
	"errors"
	"testing"

	"library-management-api/internal/models"
)

func TestPostgresBusinessRules(t *testing.T) {
	ctx, _, _, service, book, reader, reader2 := transactionSetup(t)

	check := func(err error, code string) {
		t.Helper()

		var apiErr *APIError

		if !errors.As(err, &apiErr) || apiErr.Code != code {
			t.Fatalf("Expected %s, got %v", code, err)
		}
	}

	_, err := service.CreateReader(ctx, models.Reader{
		FirstName: "Test",
		LastName:  "Duplicate",
		Email:     reader.Email,
		Age:       21,
		IsActive:  true,
	})

	check(err, "EMAIL_ALREADY_EXISTS")

	reader2.IsActive = false

	_, err = service.UpdateReader(ctx, reader2.ID, *reader2)

	if err != nil {
		t.Fatal(err)
	}

	_, err = service.BorrowBook(ctx, book.ID, reader2.ID)
	check(err, "READER_INACTIVE")

	book.TotalCopies = 10

	_, err = service.UpdateBook(ctx, book.ID, *book)

	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 5; i++ {
		_, err := service.BorrowBook(ctx, book.ID, reader.ID)

		if err != nil {
			t.Fatal(err)
		}
	}

	_, err = service.BorrowBook(ctx, book.ID, reader.ID)
	check(err, "LOAN_LIMIT_EXCEEDED")

	check(service.DeleteBook(ctx, book.ID), "BOOK_HAS_ACTIVE_LOANS")
	check(service.DeleteReader(ctx, reader.ID), "READER_HAS_ACTIVE_LOANS")

	book.TotalCopies = 4

	_, err = service.UpdateBook(ctx, book.ID, *book)
	check(err, "INVALID_COPIES")

	count, err := service.CountActiveLoans(ctx, reader.ID)

	if err != nil {
		t.Fatal(err)
	}

	if count != 5 {
		t.Fatal("Expected exactly 5 active loans")
	}

	t.Log("All PostgreSQL business rules: OK")
}
