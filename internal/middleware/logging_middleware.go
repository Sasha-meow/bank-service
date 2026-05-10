package middleware

import (
	"bank-service/internal/logger"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// LoggingMiddleware проксирует запросы, логируя их
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		start := time.Now()
		lrw := &loggingResponseWriter{ResponseWriter: writer, statusCode: http.StatusOK}

		next.ServeHTTP(lrw, request)

		duration := time.Since(start)

		logger.Log.WithFields(logrus.Fields{
			"method":     request.Method,
			"path":       request.URL.Path,
			"status":     lrw.statusCode,
			"duration":   duration.String(),
			"ip":         request.RemoteAddr,
			"user_agent": request.UserAgent(),
		}).Info("HTTP request")
	})
}

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}
