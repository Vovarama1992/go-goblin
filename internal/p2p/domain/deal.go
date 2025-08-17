package domain

import "time"

type DealStatus string

const (
	DealStatusCreated   DealStatus = "CREATED"
	DealStatusPaid      DealStatus = "PAID"
	DealStatusConfirmed DealStatus = "CONFIRMED"
	DealStatusCancelled DealStatus = "CANCELLED"
	DealStatusDispute   DealStatus = "DISPUTE"
)

type Deal struct {
	ID          int64
	OfferID     int64
	ResponderID int64
	Status      DealStatus
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

// Вход при создании сделки
type CreateDealDTO struct {
	OfferID int64
}

// Удобная проекция для confirmPayment (нужны email продавца и сумма оффера)
type DealWithOffer struct {
	Deal
	Offer OfferInfo
}

type OfferInfo struct {
	ID        int64
	UserID    int64
	Amount    float64
	Currency  string
	UserEmail string
}

// Результат confirmPayment (после успешного перевода и разморозки)
type ConfirmResult struct {
	Message        string  `json:"message"`
	TxHash         *string `json:"tx_hash,omitempty"`
	Status         string  `json:"status"`
	FeeInUSDT      float64 `json:"fee_in_usdt,omitempty"`
	UnfrozenAmount float64 `json:"unfrozen_amount"`
}
