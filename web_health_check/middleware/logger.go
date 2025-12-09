package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		slog.Info("Request started", slog.String("method", r.Method), slog.String("url", r.URL.Path))
		next.ServeHTTP(w, r)
		slog.Info("Request completed", slog.String("method", r.Method), slog.String("url", r.URL.Path), slog.Duration("duration", time.Since(start)))
	})
}
