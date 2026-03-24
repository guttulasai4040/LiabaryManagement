package middleware

import (
	"log"
	"net/http"
	"time"
)

// Logger middleware logs request details
func Logger(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()

		// call next handler
		next.ServeHTTP(w, r)

		duration := time.Since(start)

		log.Printf(
			"%s %s %s",
			r.Method,
			r.RequestURI,
			duration,
		)
	})
}
