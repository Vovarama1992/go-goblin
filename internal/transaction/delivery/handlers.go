package txhttp

import (
	"encoding/json"
	"net/http"
	"strings"

	txmodels "github.com/Vovarama1992/go-goblin/internal/transaction/models"
	txports "github.com/Vovarama1992/go-goblin/internal/transaction/ports"
	"github.com/Vovarama1992/go-utils/logger"
)

type Handler struct {
	txService txports.Service
	logger    logger.Logger
}

func NewHandler(s txports.Service, l logger.Logger) *Handler {
	return &Handler{txService: s, logger: l}
}

// --- helpers ---

func bearerTokenFromHeader(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	if h == "" {
		return "", false
	}
	if !strings.HasPrefix(strings.ToLower(h), "bearer ") {
		return "", false
	}
	return strings.TrimSpace(h[len("Bearer "):]), true
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func badRequest(w http.ResponseWriter, msg string) {
	http.Error(w, msg, http.StatusBadRequest)
}

// --- endpoints ---

// GetUserTransactions
// @Summary      Get all transactions for current user
// @Description  Returns internal/external transactions for the authenticated user
// @Tags         transactions
// @Security     Bearer
// @Produce      json
// @Success      200  {array}   txhttp.TransactionDTO
// @Failure      401  {string}  string  "unauthorized"
// @Failure      500  {string}  string  "internal error"
// @Router       /transactions [get]
func (h *Handler) GetUserTransactions(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerTokenFromHeader(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	list, err := h.txService.GetUserTransactions(r.Context(), token)
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "transactions", Method: "GetUserTransactions"})
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	out := make([]TransactionDTO, 0, len(list))
	for _, it := range list {
		out = append(out, toTransactionDTO(it))
	}
	writeJSON(w, http.StatusOK, out)
}

// InternalTransfer
// @Summary      Create internal transfer between users
// @Tags         transactions
// @Security     Bearer
// @Accept       json
// @Produce      json
// @Param        data  body      txhttp.InternalTransferRequestDTO  true  "payload"
// @Success      201   {object}  txmodels.TransferResult
// @Failure      400   {string}  string  "invalid json"
// @Failure      401   {string}  string  "unauthorized"
// @Failure      500   {string}  string  "internal error"
// @Router       /transactions/internal-transfer [post]
func (h *Handler) InternalTransfer(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerTokenFromHeader(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var dto InternalTransferRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		badRequest(w, "invalid json")
		return
	}
	if dto.RecipientEmail == "" || dto.Amount <= 0 {
		badRequest(w, "recipient_email and positive amount required")
		return
	}

	res, err := h.txService.InternalTransfer(r.Context(), token, txmodels.InternalTransferRequest{
		RecipientEmail: dto.RecipientEmail,
		Amount:         dto.Amount,
	})
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "transactions", Method: "InternalTransfer"})
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

// ExternalTransfer
// @Summary      Create external transfer to address
// @Tags         transactions
// @Security     Bearer
// @Accept       json
// @Produce      json
// @Param        data  body      txhttp.ExternalTransferRequestDTO  true  "payload"
// @Success      201   {object}  txmodels.TransferResult
// @Failure      400   {string}  string  "invalid json"
// @Failure      401   {string}  string  "unauthorized"
// @Failure      500   {string}  string  "internal error"
// @Router       /transactions/external-transfer [post]
func (h *Handler) ExternalTransfer(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerTokenFromHeader(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var dto ExternalTransferRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		badRequest(w, "invalid json")
		return
	}
	if dto.ExternalAddress == "" || dto.Amount <= 0 {
		badRequest(w, "external_address and positive amount required")
		return
	}

	res, err := h.txService.ExternalTransfer(r.Context(), token, txmodels.ExternalTransferRequest{
		ExternalAddress: dto.ExternalAddress,
		Amount:          dto.Amount,
	})
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "transactions", Method: "ExternalTransfer"})
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

// GetMyBalance
// @Summary      Get balance for current user
// @Tags         transactions
// @Security     Bearer
// @Produce      json
// @Success      200  {object}  txmodels.BalanceResponse
// @Failure      401  {string}  string  "unauthorized"
// @Failure      500  {string}  string  "internal error"
// @Router       /transactions/balance [get]
func (h *Handler) GetMyBalance(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerTokenFromHeader(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	resp, err := h.txService.GetBalanceForCurrentUser(r.Context(), token)
	if err != nil {
		h.logger.Log(logger.LogEntry{Level: "error", Message: err.Error(), Error: err, Service: "transactions", Method: "GetMyBalance"})
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// (опционально) health для дебага (без документации)
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
