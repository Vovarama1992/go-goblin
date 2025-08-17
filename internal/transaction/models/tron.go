package models

import (
	"time"
)

type TransactionInfo struct {
	TxID           string
	Status         string
	BlockNumber    int64
	BlockTimestamp int64
	FeeInTRX       float64
	EnergyUsed     int64
	Logs           any
}

type TransferResult struct {
	TxHash      string
	Status      string // COMPLETED / FAILED
	TrackingURL string
	FeeInUSDT   float64
}

type AccountResources struct {
	EnergyLimit int64
	EnergyUsed  int64
}

// TransactionDB — модель 1-в-1 с таблицей "Transaction" в БД
type Transaction struct {
	ID           int64      `db:"id"`
	Type         string     `db:"type"`
	Currency     string     `db:"currency"`
	Amount       float64    `db:"amount"`
	FromWalletID *int64     `db:"from_wallet_id"`
	ToWalletID   *int64     `db:"to_wallet_id"`
	ExternalAddr *string    `db:"external_address"`
	Status       string     `db:"status"`
	TxHash       string     `db:"tx_hash"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    *time.Time `db:"updated_at"`
}
