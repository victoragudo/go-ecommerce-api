package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/victoragudo/go-ecommerce-api/app/api"
)

func Timeout(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			done := make(chan struct{})

			go func() {
				next.ServeHTTP(w, r.WithContext(ctx))
				close(done)
			}()

			select {
			case <-done:
				return
			case <-ctx.Done():
				requestID := GetRequestID(r.Context())
				slog.Warn("request timeout",
					"request_id", requestID,
					"method", r.Method,
					"path", r.URL.Path,
					"timeout", timeout.String(),
				)
				api.ErrorResponse(w, http.StatusGatewayTimeout, "request timeout")
			}
		})
	}
}
