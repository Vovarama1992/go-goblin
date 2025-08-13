package authhttp

// RegisterDTO — входящие данные для регистрации
type RegisterDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required"`
}

// LoginDTO — входящие данные для логина
type LoginDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResponseDTO — ответ при успешном логине
type LoginResponseDTO struct {
	Token string `json:"token"`
}
