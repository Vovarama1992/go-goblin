package models

import "time"

type Direction string

const (
	DirectionIn  Direction = "IN"
	DirectionOut Direction = "OUT"
)

type BalanceResponse struct {
	Address     string  `json:"address"`
	TRXBalance  float64 `json:"trx_balance"`
	USDTBalance float64 `json:"usdt_balance"`
}

type UserTransaction struct {
	ID              int64      `json:"id"`
	TxHash          *string    `json:"tx_hash,omitempty"`
	Type            string     `json:"type"`   // INTERNAL | EXTERNAL_OUTGOING | ...
	Status          string     `json:"status"` // COMPLETED | FAILED | PENDING ...
	Amount          float64    `json:"amount"`
	Currency        string     `json:"currency"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
	Direction       *Direction `json:"direction,omitempty"`
	SenderEmail     *string    `json:"sender_email,omitempty"`
	RecipientEmail  *string    `json:"recipient_email,omitempty"`
	ExternalAddress *string    `json:"external_address,omitempty"`
}

type TxStatusOnChain struct {
	TxID             string  `json:"txid"`
	Status           string  `json:"status"` // SUCCESS | FAILED
	BlockNumber      int64   `json:"block_number"`
	BlockTimestampMs int64   `json:"block_timestamp_ms"`
	FeeInTRX         float64 `json:"fee_in_trx"`
	EnergyUsageTotal int64   `json:"energy_usage_total"`
}

type InternalTransferRequest struct {
	RecipientEmail string  `json:"recipient_email"`
	Amount         float64 `json:"amount"` // USDT
}

type ExternalTransferRequest struct {
	ExternalAddress string  `json:"external_address"`
	Amount          float64 `json:"amount"` // USDT
}

type TransactionRecordStatus struct {
	ID        int64     `json:"id"`
	Status    string    `json:"status"`
	Currency  string    `json:"currency"`
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FeeEstimate struct {
	FeeInTRX float64 `json:"fee_in_trx"`
}
