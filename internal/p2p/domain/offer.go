package domain

import "time"

type OfferType string

const (
	OfferTypeBuy  OfferType = "BUY"
	OfferTypeSell OfferType = "SELL"
)

type OfferStatus string

const (
	OfferStatusActive    OfferStatus = "ACTIVE"
	OfferStatusCancelled OfferStatus = "CANCELLED"
)

type Offer struct {
	ID             int64
	UserID         int64
	Type           OfferType
	Amount         float64
	Price          float64
	Currency       string
	Status         OfferStatus
	CreatedAt      time.Time
	PaymentMethods []PaymentMethod
}

type PaymentMethod struct {
	ID   int64
	Name string
}

type CreateOfferDTO struct {
	Type             OfferType // "BUY" или "SELL"
	Amount           float64
	Price            float64
	Currency         string
	PaymentMethodIDs []int64
}

type OfferFilter struct {
	Type            OfferType // optional
	Currency        string    // optional
	PaymentMethodID int64     // optional
	MinAmount       float64   // optional
	MaxAmount       float64   // optional
}
