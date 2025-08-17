package ports

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/transaction/models"
)

type Service interface {
	GetBalanceForCurrentUser(ctx context.Context, token string) (*models.BalanceResponse, error)
	GetUserTransactions(ctx context.Context, token string) ([]models.UserTransaction, error)
	CheckTransactionStatus(ctx context.Context, txid string) (*models.TxStatusOnChain, error)
	InternalTransfer(ctx context.Context, token string, req models.InternalTransferRequest) (*models.TransferResult, error)
	ExternalTransfer(ctx context.Context, token string, req models.ExternalTransferRequest) (*models.TransferResult, error)
	GetTransactionStatus(ctx context.Context, transactionRecordID int64) (*models.TransactionRecordStatus, error)
	CalculateTransactionFee(ctx context.Context, fromWalletID int64, amount float64) (*models.FeeEstimate, error)
}
