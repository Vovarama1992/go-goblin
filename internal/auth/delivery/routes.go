package authhttp

import (
	"net/http"
	"time"

	"github.com/Vovarama1992/go-utils/httputil"
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes — регистрирует маршруты для auth
func RegisterRoutes(r chi.Router, h *Handler) {
	withRecover := func(h http.Handler) http.Handler {
		return httputil.RecoverMiddleware(h)
	}

	r.With(
		withRecover,
		httputil.NewRateLimiter(300, time.Minute),
	).Post("/auth/register", h.Register)

	r.With(
		withRecover,
		httputil.NewRateLimiter(300, time.Minute),
	).Post("/auth/login", h.Login)
}
