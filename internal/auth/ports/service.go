package ports

import (
	"context"

	userModels "github.com/Vovarama1992/go-goblin/internal/user/models"
)

type Service interface {
	// CreateToken генерирует JWT для пользователя
	CreateToken(user *userModels.User) (string, error)

	// ValidateToken проверяет JWT и возвращает id пользователя
	ValidateToken(token string) (int64, error)

	// Register создаёт пользователя и привязывает к нему Tron-кошелёк
	Register(ctx context.Context, email, password, name string) (int64, string, error)

	ValidateUser(ctx context.Context, email, password string) (*userModels.User, error)
}
