package dealhttp

import (
	"encoding/json"
	"net/http"

	p2pdomain "github.com/Vovarama1992/go-goblin/internal/p2p/domain"
	p2pports "github.com/Vovarama1992/go-goblin/internal/p2p/ports"
	"github.com/Vovarama1992/go-utils/logger"
)

type Handler struct {
	svc    p2pports.DealService
	logger logger.Logger
}

func NewHandler(s p2pports.DealService, l logger.Logger) *Handler {
	return &Handler{svc: s, logger: l}
}

// --- endpoints ---

// CreateDeal godoc
// @Summary Создание сделки по офферу
// @Description Создать новую сделку (статус = CREATED)
// @Tags P2P Deals
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param input body CreateDealRequestDTO true "Offer ID"
// @Success 201 {object} DealResponseDTO
// @Failure 400 {object} map[string]string
// @Router /p2p/deals/create [patch]
func (h *Handler) CreateDeal(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerTokenFromHeader(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var dto CreateDealRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		badRequest(w, "invalid json")
		return
	}
	if dto.OfferID <= 0 {
		badRequest(w, "offer_id required")
		return
	}

	deal, err := h.svc.CreateDeal(r.Context(), token, p2pdomain.CreateDealDTO{OfferID: dto.OfferID})
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "CreateDeal"})
		http.Error(w, "cannot create deal", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, toDealDTO(deal))
}

// MarkPaid godoc
// @Summary Покупатель отмечает оплату
// @Tags P2P Deals
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "Deal ID"
// @Success 200 {object} DealResponseDTO
// @Failure 400 {object} map[string]string
// @Router /p2p/deals/{id}/mark-paid [patch]
func (h *Handler) MarkPaid(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerTokenFromHeader(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	dealID, ok := parseIDParam(r, "id")
	if !ok {
		badRequest(w, "invalid id")
		return
	}

	deal, err := h.svc.MarkPaid(r.Context(), token, dealID)
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "MarkPaid"})
		http.Error(w, "cannot mark paid", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, toDealDTO(deal))
}

// ConfirmPayment godoc
// @Summary Продавец подтверждает получение средств
// @Tags P2P Deals
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "Deal ID"
// @Success 200 {object} p2pdomain.ConfirmResult
// @Failure 400 {object} map[string]string
// @Router /p2p/deals/{id}/confirm [patch]
func (h *Handler) ConfirmPayment(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerTokenFromHeader(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	dealID, ok := parseIDParam(r, "id")
	if !ok {
		badRequest(w, "invalid id")
		return
	}

	res, err := h.svc.ConfirmPayment(r.Context(), token, dealID)
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "ConfirmPayment"})
		http.Error(w, "cannot confirm", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// CancelConfirmation godoc
// @Summary Отмена подтверждения продавцом
// @Tags P2P Deals
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "Deal ID"
// @Success 200 {object} DealResponseDTO
// @Failure 400 {object} map[string]string
// @Router /p2p/deals/{id}/cancel-confirmation [patch]
func (h *Handler) CancelConfirmation(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerTokenFromHeader(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	dealID, ok := parseIDParam(r, "id")
	if !ok {
		badRequest(w, "invalid id")
		return
	}

	deal, err := h.svc.CancelConfirmation(r.Context(), token, dealID)
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "CancelConfirmation"})
		http.Error(w, "cannot cancel confirmation", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, toDealDTO(deal))
}

// CancelDeal godoc
// @Summary Отмена сделки (до CONFIRMED)
// @Tags P2P Deals
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "Deal ID"
// @Success 200 {object} DealResponseDTO
// @Failure 400 {object} map[string]string
// @Router /p2p/deals/{id}/cancel [patch]
func (h *Handler) CancelDeal(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerTokenFromHeader(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	dealID, ok := parseIDParam(r, "id")
	if !ok {
		badRequest(w, "invalid id")
		return
	}

	deal, err := h.svc.CancelDeal(r.Context(), token, dealID)
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "CancelDeal"})
		http.Error(w, "cannot cancel deal", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, toDealDTO(deal))
}

// OpenDispute godoc
// @Summary Открытие спора по сделке
// @Tags P2P Deals
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer <token>"
// @Param id path int true "Deal ID"
// @Success 200 {object} DealResponseDTO
// @Failure 400 {object} map[string]string
// @Router /p2p/deals/{id}/dispute [patch]
func (h *Handler) OpenDispute(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerTokenFromHeader(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	dealID, ok := parseIDParam(r, "id")
	if !ok {
		badRequest(w, "invalid id")
		return
	}

	deal, err := h.svc.OpenDispute(r.Context(), token, dealID)
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "p2p", Method: "OpenDispute"})
		http.Error(w, "cannot open dispute", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, toDealDTO(deal))
}
