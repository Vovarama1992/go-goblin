package ports

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/user/models"
	walletModels "github.com/Vovarama1992/go-goblin/internal/wallet/models"
)

type UserService interface {
	// Вернуть юзера по ID
	GetByID(ctx context.Context, id int64) (*models.User, error)

	// Вернуть юзера по email
	GetByEmail(ctx context.Context, email string) (*models.User, error)

	// Создать нового юзера
	Create(ctx context.Context, email, hashedPassword, name string) (int64, error)

	// Вернуть юзера и его кошельки
	GetUserWithWallets(ctx context.Context, id int64) (*models.User, []walletModels.Wallet, error)
}
