package dealhttp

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

	protected := r.With(
		withRecover,
		httputil.NewRateLimiter(300, time.Minute),
		middleware.AuthMiddleware(authService),
	)

	protected.Route("/p2p/deals", func(rr chi.Router) {
		rr.Patch("/create", h.CreateDeal)             // как в Nest
		rr.Patch("/{id}/mark-paid", h.MarkPaid)       // как в Nest
		rr.Patch("/{id}/mark-seen", h.ConfirmPayment) // как в Nest
		rr.Patch("/{id}/dispute", h.OpenDispute)      // как в Nest
		rr.Patch("/{id}/cancel", h.CancelDeal)        // как в Nest
	})
}
