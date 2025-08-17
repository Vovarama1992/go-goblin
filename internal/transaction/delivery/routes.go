package txhttp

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

	// теперь по одному
	protected.Get("/transactions", h.GetUserTransactions)
	protected.Post("/transactions/internal-transfer", h.InternalTransfer)
	protected.Post("/transactions/external-transfer", h.ExternalTransfer)
	protected.Get("/transactions/balance", h.GetMyBalance)
}
