package ports

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/wallet/models"
)

type Service interface {
	CreateTronWallet(ctx context.Context, userID int64) (walletID int64, address string, err error)

	GetTRXBalance(ctx context.Context, address string) (float64, error)
	CalculateUSDTOnChain(ctx context.Context, walletID int64) (float64, error)

	GetWalletBalance(ctx context.Context, walletID int64) (trx float64, usdt float64, err error)
	GetUserWalletsWithBalances(ctx context.Context, userID int64) ([]models.WalletWithBalances, error)
	GetWalletsByUserID(ctx context.Context, userID int64) ([]models.Wallet, error)

	GetWalletsByUserEmail(ctx context.Context, email string) ([]models.Wallet, error)
	GetDecryptedPrivateKey(ctx context.Context, walletID int64) (string, error)
	GetUSDTFrozen(ctx context.Context, walletID int64) (float64, error)
	GetWalletByID(ctx context.Context, walletID int64) (*models.Wallet, error)
}
