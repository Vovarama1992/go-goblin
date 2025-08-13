package userhttp

import (
	"encoding/json"
	"net/http"

	userports "github.com/Vovarama1992/go-goblin/internal/user/ports"
	"github.com/Vovarama1992/go-goblin/pkg/middleware"
	"github.com/Vovarama1992/go-utils/logger"
)

// Handler wires user service + logger
type Handler struct {
	userService userports.UserService
	logger      logger.Logger
}

func NewHandler(userService userports.UserService, l logger.Logger) *Handler {
	return &Handler{userService: userService, logger: l}
}

// GetMe
// @Summary Получить данные текущего пользователя с кошельками
// @Description Возвращает информацию о текущем пользователе и его кошельках
// @Tags users
// @Security Bearer
// @Produce json
// @Success 200 {object} UserWithWalletsDTO
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal Server Error"
// @Router /users/me [get]
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, wallets, err := h.userService.GetUserWithWallets(r.Context(), userID)
	if err != nil {
		h.logger.Log(logger.LogEntry{
			Level:   "error",
			Message: err.Error(),
			Error:   err,
			Service: "user",
			Method:  "GetMe",
		})
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if user == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	resp := UserWithWalletsDTO{
		ID:    user.ID,
		Email: user.Email,
		Name:  user.Name,
	}
	resp.Wallets = make([]WalletDTO, 0, len(wallets))
	for _, wlt := range wallets {
		resp.Wallets = append(resp.Wallets, WalletDTO{
			ID:         wlt.ID,
			Address:    wlt.Address,
			Blockchain: wlt.Blockchain,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
