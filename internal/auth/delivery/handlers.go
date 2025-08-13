package authhttp

import (
	"encoding/json"
	"net/http"

	authports "github.com/Vovarama1992/go-goblin/internal/auth/ports"
	userModels "github.com/Vovarama1992/go-goblin/internal/user/models"
	"github.com/Vovarama1992/go-utils/logger"
)

// Handler wires auth service + logger
type Handler struct {
	authService authports.Service
	logger      logger.Logger
}

func NewHandler(authService authports.Service, l logger.Logger) *Handler {
	return &Handler{authService: authService, logger: l}
}

// Register
// @Summary Регистрация нового пользователя
// @Description Создаёт пользователя и Tron-кошелёк
// @Tags auth
// @Accept json
// @Produce json
// @Param input body RegisterDTO true "Регистрационные данные"
// @Success 201 {string} string "User registered successfully with wallet"
// @Failure 400 {string} string "Bad request"
// @Failure 500 {string} string "Internal server error"
// @Router /auth/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var dto RegisterDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	_, _, err := h.authService.Register(r.Context(), dto.Email, dto.Password, dto.Name)
	if err != nil {
		h.logger.Log(logger.LogEntry{
			Level:   "error",
			Message: err.Error(),
			Error:   err,
			Service: "auth",
			Method:  "Register",
		})
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("User registered successfully with wallet"))
}

// Login
// @Summary Логин пользователя
// @Description Проверяет email и пароль, возвращает JWT токен
// @Tags auth
// @Accept json
// @Produce json
// @Param input body LoginDTO true "Данные для входа"
// @Success 200 {object} LoginResponseDTO
// @Failure 400 {string} string "Bad request"
// @Failure 401 {string} string "Invalid credentials"
// @Router /auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var dto LoginDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.authService.ValidateUser(r.Context(), dto.Email, dto.Password)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := h.authService.CreateToken(&userModels.User{
		ID:    user.ID,
		Email: user.Email,
		Name:  user.Name,
	})
	if err != nil {
		http.Error(w, "failed to create token", http.StatusInternalServerError)
		return
	}

	resp := LoginResponseDTO{Token: token}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
