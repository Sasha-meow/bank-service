package middleware

import (
	"bank-service/internal/constant"
	"bank-service/internal/util"
	"context"
	"net/http"
	"strings"
)

type contextKey string

const (
	UserIDKey   contextKey = "user_id"
	UserRoleKey contextKey = "role"
)

// AuthMiddleware проксирует запросы, валидируя токен и запрещая неавторизованные запросы
func AuthMiddleware(jwtManager *util.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {

			authHeader := request.Header.Get("Authorization")
			if authHeader == "" {
				util.WriteJSONResponseWithMessage(writer, http.StatusUnauthorized, constant.ErrorUnauthorized)
				return
			}

			// Проверяем формат "Bearer <token>"
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				util.WriteJSONResponseWithMessage(writer, http.StatusUnauthorized, constant.ErrorInvalidToken)
				return
			}

			token := parts[1]

			userID, role, err := jwtManager.Validate(token)
			if err != nil {
				util.WriteJSONResponseWithMessage(writer, http.StatusUnauthorized, constant.ErrorInvalidToken)
				return
			}

			ctx := context.WithValue(request.Context(), UserIDKey, userID)
			ctx = context.WithValue(ctx, UserRoleKey, role)
			next.ServeHTTP(writer, request.WithContext(ctx))
		})
	}
}

// GetUserID извлекает user_id из контекста
func GetUserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(UserIDKey).(int64)
	return userID, ok
}

// GetUserRole извлекает роль из контекста
func GetUserRole(ctx context.Context) (string, bool) {
	userRole, ok := ctx.Value(UserRoleKey).(string)
	return userRole, ok
}

// GetUserIDFromRequest хелпер для извлечения user_id внутри запроса
func GetUserIDFromRequest(writer http.ResponseWriter, request *http.Request) (int64, bool) {
	userID, ok := GetUserID(request.Context())
	if !ok {
		util.WriteJSONResponseWithMessage(writer, http.StatusUnauthorized, constant.ErrorUnauthorized)
		return 0, false
	}

	return userID, true
}
