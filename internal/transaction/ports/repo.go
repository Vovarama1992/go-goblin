package ports

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/transaction/models"
)

// TransactionWithUsers — транзакция + e-mail владельцев кошельков (если они есть).
type TransactionWithUsers struct {
	models.Transaction
	FromEmail *string
	ToEmail   *string
}

type TransactionRepo interface {
	// Сохраняем внутренний перевод
	CreateInternalTransfer(ctx context.Context, tx models.Transaction) (int64, error)

	// Сохраняем исходящий внешний перевод
	CreateExternalTransfer(ctx context.Context, tx models.Transaction) (int64, error)

	// Возвращает транзакции, где fromWalletId или toWalletId входят в walletIDs,
	// вместе с email'ами (если кошельки принадлежат нашим юзерам).
	ListByWalletIDs(ctx context.Context, walletIDs []int64) ([]TransactionWithUsers, error)

	FindByID(ctx context.Context, id int64) (*models.Transaction, error)
}
