package ports

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/transaction/models"
)

type TransactionRepo interface {
	CreateInternalTransfer(ctx context.Context, tx models.Transaction) (int64, error)
	CreateExternalTransfer(ctx context.Context, tx models.Transaction) (int64, error)
}
