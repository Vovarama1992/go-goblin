package models

import "time"

type Wallet struct {
	ID                  int64
	UserID              *int64
	Address             string
	EncryptedPrivateKey *string
	Blockchain          string
	CreatedAt           time.Time
	UpdatedAt           *time.Time
}

type WalletBalance struct {
	WalletID  int64
	Currency  string
	Balance   float64
	Frozen    float64
	UpdatedAt *time.Time
}

type WalletWithBalances struct {
	Wallet
	TRX  float64
	USDT float64
}
