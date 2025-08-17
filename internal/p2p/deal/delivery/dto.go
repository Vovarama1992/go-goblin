package dealhttp

import (
	"time"

	p2pdomain "github.com/Vovarama1992/go-goblin/internal/p2p/domain"
)

type CreateDealRequestDTO struct {
	OfferID int64 `json:"offer_id"`
}

type DealDTO struct {
	ID          int64                `json:"id"`
	OfferID     int64                `json:"offer_id"`
	ResponderID int64                `json:"responder_id"`
	Status      p2pdomain.DealStatus `json:"status"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   *time.Time           `json:"updated_at,omitempty"`
}

func toDealDTO(d *p2pdomain.Deal) DealDTO {
	return DealDTO{
		ID:          d.ID,
		OfferID:     d.OfferID,
		ResponderID: d.ResponderID,
		Status:      d.Status,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}
