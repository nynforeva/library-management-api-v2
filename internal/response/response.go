package response

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"library-management-api/internal/services"
)

type Response struct {
	StatusCode   int     `json:"statusCode"`
	IsSuccess    bool    `json:"isSuccess"`
	Result       any     `json:"result"`
	ErrorCode    *string `json:"errorCode"`
	ErrorMessage *string `json:"errorMessage"`
}

func Write(w http.ResponseWriter, status int, data Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func Success(w http.ResponseWriter, status int, result any) {
	Write(w, status, Response{
		StatusCode: status,
		IsSuccess:  true,
		Result:     result,
	})
}

func Error(w http.ResponseWriter, status int, code, message string) {
	Write(w, status, Response{
		StatusCode:   status,
		IsSuccess:    false,
		Result:       nil,
		ErrorCode:    &code,
		ErrorMessage: &message,
	})
}

func HandleError(w http.ResponseWriter, err error) {
	var apiError *services.APIError

	if errors.As(err, &apiError) {
		Error(w, apiError.Status, apiError.Code, apiError.Message)
		return
	}

	var networkError net.Error

	if errors.Is(err, driver.ErrBadConn) ||
		errors.Is(err, sql.ErrConnDone) ||
		errors.Is(err, context.DeadlineExceeded) ||
		errors.As(err, &networkError) {

		Error(w, 503, "DATABASE_UNAVAILABLE", "База данных недоступна")
		return
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch {
		case strings.HasPrefix(pgErr.Code, "08"),
			pgErr.Code == "57P01",
			pgErr.Code == "57P02",
			pgErr.Code == "57P03",
			pgErr.Code == "53300":

			Error(w, 503, "DATABASE_UNAVAILABLE", "База данных недоступна")

		case pgErr.Code == "23505":
			Error(w, 409, "DUPLICATE_DATA", "Такие данные уже существуют")

		case pgErr.Code == "23503":
			Error(w, 409, "RELATED_DATA", "Обнаружены связанные данные")

		case pgErr.Code == "23514",
			pgErr.Code == "23502",
			pgErr.Code == "22003":

			Error(w, 400, "INVALID_DATA", "Некорректные данные")

		default:
			Error(w, 500, "DATABASE_ERROR", "Ошибка базы данных")
		}

		return
	}

	Error(w, 500, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
}
