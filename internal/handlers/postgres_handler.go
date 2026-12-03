package handlers

import (
	"net/http"
	"strconv"

	"library-management-api/internal/models"
	"library-management-api/internal/response"
	"library-management-api/internal/services"
)

type PostgresHandler struct {
	Service *services.PostgresService
}

func NewPostgresHandler(service *services.PostgresService) *PostgresHandler {
	return &PostgresHandler{Service: service}
}

func (h *PostgresHandler) GetBooks(w http.ResponseWriter, r *http.Request) {
	result, err := h.Service.GetBooks(r.Context())
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) GetBook(w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	result, err := h.Service.GetBook(r.Context(), id)
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book

	if !ReadJSON(w, r, &book) {
		return
	}

	result, err := h.Service.CreateBook(r.Context(), book)
	SendResult(w, 201, result, err)
}

func (h *PostgresHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	var book models.Book

	if !ReadJSON(w, r, &book) {
		return
	}

	result, err := h.Service.UpdateBook(r.Context(), id, book)
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	err := h.Service.DeleteBook(r.Context(), id)
	SendResult(w, 200, "Книга успешно удалена", err)
}

func (h *PostgresHandler) SearchBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	title := query.Get("title")
	author := query.Get("author")
	genre := query.Get("genre")

	year := 0

	if query.Has("year") {
		value, err := strconv.Atoi(query.Get("year"))

		if err != nil || value <= 0 {
			response.Error(w, 400, "INVALID_YEAR", "Некорректный год")
			return
		}

		year = value
	}

	result, err := h.Service.SearchBooks(
		r.Context(),
		title,
		author,
		genre,
		year,
	)

	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) GetReaders(w http.ResponseWriter, r *http.Request) {
	result, err := h.Service.GetReaders(r.Context())
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) GetReader(w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	result, err := h.Service.GetReader(r.Context(), id)
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) CreateReader(w http.ResponseWriter, r *http.Request) {
	var reader models.Reader

	if !ReadJSON(w, r, &reader) {
		return
	}

	result, err := h.Service.CreateReader(r.Context(), reader)
	SendResult(w, 201, result, err)
}

func (h *PostgresHandler) UpdateReader(w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	var reader models.Reader

	if !ReadJSON(w, r, &reader) {
		return
	}

	result, err := h.Service.UpdateReader(r.Context(), id, reader)
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) DeleteReader(w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	err := h.Service.DeleteReader(r.Context(), id)
	SendResult(w, 200, "Читатель успешно удалён", err)
}

func (h *PostgresHandler) SearchReaders(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	result, err := h.Service.SearchReaders(r.Context(), name)
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) GetReaderLoans(w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	result, err := h.Service.GetReaderLoans(r.Context(), id)
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) GetLoans(w http.ResponseWriter, r *http.Request) {
	result, err := h.Service.GetLoans(r.Context())
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) GetLoan(w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	result, err := h.Service.GetLoan(r.Context(), id)
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) BorrowBook(w http.ResponseWriter, r *http.Request) {
	var data struct {
		BookID   int `json:"bookId"`
		ReaderID int `json:"readerId"`
	}

	if !ReadJSON(w, r, &data) {
		return
	}

	if data.BookID <= 0 || data.ReaderID <= 0 {
		response.Error(w, 400, "INVALID_DATA", "Некорректный ID книги или читателя")
		return
	}

	result, err := h.Service.BorrowBook(
		r.Context(),
		data.BookID,
		data.ReaderID,
	)

	SendResult(w, 201, result, err)
}

func (h *PostgresHandler) ReturnBook(w http.ResponseWriter, r *http.Request) {
	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	result, err := h.Service.ReturnBook(r.Context(), id)
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) GetActiveLoans(w http.ResponseWriter, r *http.Request) {
	result, err := h.Service.GetActiveLoans(r.Context())
	SendResult(w, 200, result, err)
}

func (h *PostgresHandler) GetStatistics(w http.ResponseWriter, r *http.Request) {
	result, err := h.Service.GetStatistics(r.Context())
	SendResult(w, 200, result, err)
}
