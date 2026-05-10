package util

import (
	"bank-service/internal/model"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// WriteJSONResponse отправляет JSON-ответ с указанным статусом
func WriteJSONResponse[T any](writer http.ResponseWriter, status int, data T) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)

	if err := json.NewEncoder(writer).Encode(data); err != nil {
		http.Error(writer, "Failed to encode response", http.StatusInternalServerError)
	}
}

// WriteJSONResponseWithMessage отправляет JSON-ответ с полем Message (для единообразия ответов)
func WriteJSONResponseWithMessage(writer http.ResponseWriter, status int, message string) {
	response := model.MessageResponse{
		Message: message,
	}
	WriteJSONResponse(writer, status, response)
}

// decodeJSONRequest декодирует JSON из тела запроса в указанный тип
func decodeJSONRequest[T any](writer http.ResponseWriter, request *http.Request) *T {
	var req T
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		WriteJSONResponseWithMessage(writer, http.StatusBadRequest, "Invalid request format")
		return nil
	}
	return &req
}

// DecodeAndValidateJSONRequest декодирует JSON и валидирует структуру
func DecodeAndValidateJSONRequest[T any](writer http.ResponseWriter, request *http.Request) (*T, bool) {
	req := decodeJSONRequest[T](writer, request)
	if req == nil {
		return nil, false
	}

	if err := ValidateStruct(req); err != nil {
		WriteJSONResponseWithMessage(writer, http.StatusBadRequest, err.Error())
		return nil, false
	}

	return req, true
}

// GetPathParamInt64 извлекает числовой параметр из URL пути
func GetPathParamInt64(request *http.Request, name string) (int64, bool) {
	vars := mux.Vars(request)
	value, err := strconv.ParseInt(vars[name], 10, 64)
	if err != nil {
		return 0, false
	}

	return value, true
}

// GetQueryParamInt извлекает целочисленный query-параметр
func GetQueryParamInt(request *http.Request, name string, defaultValue int) int {
	value, err := strconv.Atoi(request.URL.Query().Get(name))
	if err != nil {
		return defaultValue
	}
	return value
}
