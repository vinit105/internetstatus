package middleware

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"internetstatus/internal/metrics"
)

func Recovery(logger *slog.Logger, metrics *metrics.Metrics) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					metrics.IncPanic()
					logger.Error("panic recovered",
						"request_id", RequestIDFromContext(r.Context()),
						"error", recovered,
					)
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					_ = json.NewEncoder(w).Encode(map[string]string{"error": "internal server error"})
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
