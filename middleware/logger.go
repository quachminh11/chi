package middleware

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// Logger is a middleware that logs the start and end of each request.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := NewWrapResponseWriter(w, r.ProtoMajor)
		t1 := time.Now()

		defer func() {
			// Capture the route pattern before the context is potentially cleared
			pattern := chi.RouteContext(r.Context()).RoutePattern()
			// Log the request using the captured pattern
			logRequest(ww, r, t1, pattern)
		}()

		next.ServeHTTP(ww, r)
	})
}

func logRequest(ww WrapResponseWriter, r *http.Request, t1 time.Time, pattern string) {
	// Implementation of logging logic using the captured pattern
	// ...
}