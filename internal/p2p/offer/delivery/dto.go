package offerhttp

import (
	"time"

	p2pdomain "github.com/Vovarama1992/go-goblin/internal/p2p/domain"
)

type CreateOfferRequestDTO struct {
	Type             p2pdomain.OfferType `json:"type"` // "BUY" | "SELL"
	Amount           float64             `json:"amount"`
	Price            float64             `json:"price"`
	Currency         string              `json:"currency"`           // e.g. "USDT"
	PaymentMethodIDs []int64             `json:"payment_method_ids"` // [1,2,3]
}

type OfferDTO struct {
	ID             int64                 `json:"id"`
	UserID         int64                 `json:"user_id"`
	Type           p2pdomain.OfferType   `json:"type"`
	Amount         float64               `json:"amount"`
	Price          float64               `json:"price"`
	Currency       string                `json:"currency"`
	Status         p2pdomain.OfferStatus `json:"status"`
	CreatedAt      time.Time             `json:"created_at"`
	PaymentMethods []PaymentMethodDTO    `json:"payment_methods,omitempty"`
}

type PaymentMethodDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func toOfferDTO(o p2pdomain.Offer) OfferDTO {
	pm := make([]PaymentMethodDTO, 0, len(o.PaymentMethods))
	for _, p := range o.PaymentMethods {
		pm = append(pm, PaymentMethodDTO{ID: p.ID, Name: p.Name})
	}
	return OfferDTO{
		ID:             o.ID,
		UserID:         o.UserID,
		Type:           o.Type,
		Amount:         o.Amount,
		Price:          o.Price,
		Currency:       o.Currency,
		Status:         o.Status,
		CreatedAt:      o.CreatedAt,
		PaymentMethods: pm,
	}
}
