package ports

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/user/models"
)

type UserRepo interface {
	GetByID(ctx context.Context, id int64) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Create(ctx context.Context, email, hashedPassword, name string) (int64, error)
}
