package middleware

import (
	"log"
	"net/http"
	"time"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{w, http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Log incoming request BEFORE it hits the handler
		log.Printf(
			"[%s] --> method=%s endpoint=%s",
			start.Format(time.RFC3339),
			r.Method,
			r.URL.Path,
		)

		wrapped := newResponseWriter(w)
		next.ServeHTTP(wrapped, r)

		// Log response AFTER handler finishes
		log.Printf(
			"[%s] <-- method=%s endpoint=%s status=%d duration=%s",
			time.Now().Format(time.RFC3339),
			r.Method,
			r.URL.Path,
			wrapped.statusCode,
			time.Since(start),
		)
	})
}
