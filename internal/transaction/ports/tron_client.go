package ports

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/transaction/models"
)

type TronClient interface {
	GetTransactionInfo(ctx context.Context, txid string) (*models.TransactionInfo, error)
	TransferUSDT(ctx context.Context, senderAddr, senderPK, recipientAddr string, amount float64) (*models.TransferResult, error)
	SimulateTransferFee(ctx context.Context, fromAddr string, amount float64) (feeTRX float64, err error)
	GetAccountResources(ctx context.Context, address string) (*models.AccountResources, error)
	FreezeBalanceForEnergy(ctx context.Context, address, privateKey string, amountTRX float64) error
}
