package services

import (
	"net/mail"
	"strings"

	"library-management-api/internal/models"
)

type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string {
	return e.Message
}

func ValidateBook(book *models.Book) error {
	book.Title = strings.TrimSpace(book.Title)
	book.Author = strings.TrimSpace(book.Author)
	book.Genre = strings.TrimSpace(book.Genre)

	if book.Title == "" || book.Author == "" || book.Genre == "" {
		return &APIError{400, "INVALID_BOOK", "Заполните обязательные поля"}
	}

	if book.Year <= 0 || book.TotalCopies <= 0 {
		return &APIError{400, "INVALID_BOOK", "Некорректный год или количество экземпляров"}
	}

	return nil
}

func ValidateReader(reader *models.Reader) error {
	reader.FirstName = strings.TrimSpace(reader.FirstName)
	reader.LastName = strings.TrimSpace(reader.LastName)
	reader.Email = strings.ToLower(strings.TrimSpace(reader.Email))

	if reader.FirstName == "" || reader.LastName == "" {
		return &APIError{400, "INVALID_READER", "Имя и фамилия обязательны"}
	}

	address, err := mail.ParseAddress(reader.Email)

	if err != nil || address.Address != reader.Email {
		return &APIError{400, "INVALID_EMAIL", "Некорректный Email"}
	}

	if reader.Age <= 0 || reader.Age > 120 {
		return &APIError{400, "INVALID_AGE", "Некорректный возраст"}
	}

	return nil
}

const MaxActiveLoans = 5
const LoanPeriodDays = 14

func DecreaseAvailableCopies(book *models.Book) {
	book.AvailableCopies--
}

func IncreaseAvailableCopies(book *models.Book) {
	book.AvailableCopies++
}

type PopularBook struct {
	BookID    int    `json:"bookId"`
	Title     string `json:"title"`
	LoanCount int    `json:"loanCount"`
}

type Statistics struct {
	TotalBooks             int           `json:"totalBooks"`
	TotalCopies            int           `json:"totalCopies"`
	AvailableCopies        int           `json:"availableCopies"`
	TotalReaders           int           `json:"totalReaders"`
	ActiveLoans            int           `json:"activeLoans"`
	OverdueLoans           int           `json:"overdueLoans"`
	AvailabilityPercentage float64       `json:"availabilityPercentage"`
	TopBooks               []PopularBook `json:"topBooks"`
	MonthlyLoans           [12]int       `json:"monthlyLoans"`
}

func CalculateAvailability(available, total int) float64 {
	if total == 0 {
		return 0
	} else {
		return float64(available) / float64(total) * 100
	}
}
