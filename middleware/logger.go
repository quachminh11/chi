package middleware

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

// Logger is a middleware that logs the start and end of each request.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		
		rctx := chi.RouteContext(r.Context())
		if rctx != nil {
			pattern := strings.Join(rctx.RoutePatterns, "")
			// Log the pattern here or use it for metrics
			_ = pattern
		}
	})
}