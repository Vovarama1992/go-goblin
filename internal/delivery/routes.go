package delivery

import (
	"net/http"
	"time"

	"github.com/Vovarama1992/go-utils/httputil"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router) {
	withRecover := func(h http.Handler) http.Handler {
		return httputil.RecoverMiddleware(h)
	}

	withRateLimit := func(rps int, per time.Duration) func(http.Handler) http.Handler {
		return httputil.NewRateLimiter(rps, per)
	}

	// example route
	r.With(
		withRecover,
		withRateLimit(10, time.Minute),
	).Get("/example", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("example route"))
	})
}
