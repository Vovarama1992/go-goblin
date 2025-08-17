package offerhttp

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	p2pdomain "github.com/Vovarama1992/go-goblin/internal/p2p/domain"
	p2pports "github.com/Vovarama1992/go-goblin/internal/p2p/ports"
	"github.com/Vovarama1992/go-utils/logger"
)

type Handler struct {
	svc    p2pports.OfferService
	logger logger.Logger
}

func NewHandler(s p2pports.OfferService, l logger.Logger) *Handler {
	return &Handler{svc: s, logger: l}
}

// CreateOffer godoc
// @Summary Создание нового оффера
// @Tags P2P Offers
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param input body CreateOfferRequestDTO true "Offer data"
// @Success 201 {object} OfferDTO
// @Failure 400 {object} map[string]string
// @Router /p2p/offers/create [post]
func (h *Handler) CreateOffer(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerTokenFromHeader(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var dto CreateOfferRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		badRequest(w, "invalid json")
		return
	}
	if dto.Type == "" || dto.Amount <= 0 || dto.Price <= 0 || dto.Currency == "" {
		badRequest(w, "type, amount, price, currency required")
		return
	}

	created, err := h.svc.CreateOffer(r.Context(), token, p2pdomain.CreateOfferDTO{
		Type:             dto.Type,
		Amount:           dto.Amount,
		Price:            dto.Price,
		Currency:         dto.Currency,
		PaymentMethodIDs: dto.PaymentMethodIDs,
	})
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "CreateOffer"})
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, toOfferDTO(*created))
}

// GetAllOffers godoc
// @Summary Получить список всех офферов
// @Tags P2P Offers
// @Produce json
// @Success 200 {array} OfferDTO
// @Failure 500 {object} map[string]string
// @Router /p2p/offers/all [get]
func (h *Handler) GetAllOffers(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.GetAllOffers(r.Context())
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "GetAllOffers"})
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	out := make([]OfferDTO, 0, len(list))
	for _, o := range list {
		out = append(out, toOfferDTO(o))
	}
	writeJSON(w, http.StatusOK, out)
}

// GetOfferByID godoc
// @Summary Получить оффер по ID
// @Tags P2P Offers
// @Produce json
// @Param id path int true "Offer ID"
// @Success 200 {object} OfferDTO
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /p2p/offers/by-id/{id} [get]
func (h *Handler) GetOfferByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/p2p/offers/by-id/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		badRequest(w, "invalid id")
		return
	}
	o, err := h.svc.GetOfferByID(r.Context(), id)
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "GetOfferByID"})
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, toOfferDTO(*o))
}

// GetAvailableOffers godoc
// @Summary Получить список доступных офферов (с фильтрами)
// @Tags P2P Offers
// @Produce json
// @Param type query string false "BUY или SELL"
// @Param currency query string false "USDT"
// @Param paymentMethodId query int false "ID метода оплаты"
// @Param minAmount query number false "Мин. сумма"
// @Param maxAmount query number false "Макс. сумма"
// @Success 200 {array} OfferDTO
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /p2p/offers/available [get]
func (h *Handler) GetAvailableOffers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var f p2pdomain.OfferFilter

	if t := q.Get("type"); t != "" {
		f.Type = p2pdomain.OfferType(strings.ToUpper(t))
	}
	if c := q.Get("currency"); c != "" {
		f.Currency = c
	}
	if v := q.Get("paymentMethodId"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil && id > 0 {
			f.PaymentMethodID = id
		} else {
			badRequest(w, "invalid paymentMethodId")
			return
		}
	}
	if v := q.Get("minAmount"); v != "" {
		if a, err := strconv.ParseFloat(v, 64); err == nil && a >= 0 {
			f.MinAmount = a
		} else {
			badRequest(w, "invalid minAmount")
			return
		}
	}
	if v := q.Get("maxAmount"); v != "" {
		if a, err := strconv.ParseFloat(v, 64); err == nil && a >= 0 {
			f.MaxAmount = a
		} else {
			badRequest(w, "invalid maxAmount")
			return
		}
	}

	list, err := h.svc.GetAvailableOffers(r.Context(), f)
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "GetAvailableOffers"})
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	out := make([]OfferDTO, 0, len(list))
	for _, o := range list {
		out = append(out, toOfferDTO(o))
	}
	writeJSON(w, http.StatusOK, out)
}

// GetUserOffers godoc
// @Summary Получить список офферов пользователя
// @Tags P2P Offers
// @Produce json
// @Param userId path int true "User ID"
// @Success 200 {array} OfferDTO
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /p2p/offers/user/{userId} [get]
func (h *Handler) GetUserOffers(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/p2p/offers/user/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		badRequest(w, "invalid userId")
		return
	}
	userID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || userID <= 0 {
		badRequest(w, "invalid userId")
		return
	}
	list, err := h.svc.GetOffersByUser(r.Context(), userID)
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "GetUserOffers"})
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	out := make([]OfferDTO, 0, len(list))
	for _, o := range list {
		out = append(out, toOfferDTO(o))
	}
	writeJSON(w, http.StatusOK, out)
}

// CancelOffer godoc
// @Summary Отменить оффер
// @Tags P2P Offers
// @Produce json
// @Param id path int true "Offer ID"
// @Success 200 {object} OfferDTO
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /p2p/offers/{id}/cancel [patch]
func (h *Handler) CancelOffer(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/p2p/offers/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[1] != "cancel" {
		badRequest(w, "invalid cancel path")
		return
	}
	offerID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || offerID <= 0 {
		badRequest(w, "invalid id")
		return
	}

	if err := h.svc.CancelOffer(r.Context(), offerID); err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "CancelOffer"})
		http.Error(w, "cannot cancel", http.StatusBadRequest)
		return
	}
	o, err := h.svc.GetOfferByID(r.Context(), offerID)
	if err != nil {
		http.Error(w, "not found after cancel", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, toOfferDTO(*o))
}
