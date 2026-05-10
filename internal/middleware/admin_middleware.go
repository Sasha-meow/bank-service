package middleware

import (
	"bank-service/internal/constant"
	"bank-service/internal/util"
	"net/http"
)

// AdminMiddleware проксирует запросы, проверяя роль
func AdminMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		role, ok := GetUserRole(request.Context())
		if !ok || role != constant.RoleAdmin {
			util.WriteJSONResponseWithMessage(writer, http.StatusForbidden, "access denied")
			return
		}
		next(writer, request)
	}
}
