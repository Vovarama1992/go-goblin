package ports

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/wallet/models"
)

type WalletRepo interface {
	CreateWallet(ctx context.Context, userID int64, address, encryptedPK, blockchain string) (int64, error)
	InitUSDTWalletBalance(ctx context.Context, walletID int64) error

	GetWalletByID(ctx context.Context, id int64) (*models.Wallet, error)
	GetWalletsByUserID(ctx context.Context, userID int64) ([]models.Wallet, error)

	// ⬇️ нужно для InternalTransfer (получатель по email)
	GetWalletsByUserEmail(ctx context.Context, email string) ([]models.Wallet, error)

	GetUSDTBalanceFromDB(ctx context.Context, walletID int64) (balance float64, frozen float64, err error)
	UpsertUSDTBalance(ctx context.Context, walletID int64, balance float64, frozen float64) error
}

type TronClient interface {
	CreateAccount(ctx context.Context) (address string, privateKey string, err error)
	GetTRXBalance(ctx context.Context, address string) (float64, error)
	GetUSDTBalance(ctx context.Context, address string) (float64, error)
}

type Crypto interface {
	EncryptPrivateKey(plain string) (encrypted string, err error)
	DecryptPrivateKey(encrypted string) (plain string, err error)
}
