package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"library-management-api/internal/response"
)

func ReadJSON(w http.ResponseWriter, r *http.Request, data any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(data); err != nil {
		response.Error(w, 400, "INVALID_JSON", "Некорректный JSON")
		return false
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		response.Error(w, 400, "INVALID_JSON", "Некорректный JSON")
		return false
	}

	return true
}

func ParseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		response.Error(w, 400, "INVALID_ID", "Некорректный ID")
		return 0, false
	}

	return id, true
}

func MethodNotAllowed(w http.ResponseWriter, methods string) {
	w.Header().Set("Allow", methods)
	response.Error(w, 405, "METHOD_NOT_ALLOWED", "HTTP-метод не поддерживается")
}

func SendResult(w http.ResponseWriter, status int, result any, err error) {
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, status, result)
}
