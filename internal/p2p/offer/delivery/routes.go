package offerhttp

import (
	"net/http"
	"time"

	"github.com/Vovarama1992/go-utils/httputil"
	"github.com/go-chi/chi/v5"

	authports "github.com/Vovarama1992/go-goblin/internal/auth/ports"
	"github.com/Vovarama1992/go-goblin/pkg/middleware"
)

func RegisterRoutes(r chi.Router, h *Handler, authService authports.Service) {
	withRecover := func(hh http.Handler) http.Handler {
		return httputil.RecoverMiddleware(hh)
	}

	public := r.With(
		withRecover,
		httputil.NewRateLimiter(300, time.Minute),
	)
	protected := r.With(
		withRecover,
		httputil.NewRateLimiter(300, time.Minute),
		middleware.AuthMiddleware(authService),
	)

	// base: /p2p/offers
	public.Route("/p2p/offers", func(rr chi.Router) {
		rr.Get("/all", h.GetAllOffers)
		rr.Get("/by-id/{id}", h.GetOfferByID) // Handler сам парсит, но маршрут читаемый
	})

	protected.Route("/p2p/offers", func(rr chi.Router) {
		rr.Post("/create", h.CreateOffer)
		rr.Get("/available", h.GetAvailableOffers)
		rr.Get("/user/{userId}", h.GetUserOffers)
		rr.Patch("/{id}/cancel", h.CancelOffer)
	})
}
