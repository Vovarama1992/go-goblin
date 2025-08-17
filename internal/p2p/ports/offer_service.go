package ports

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/p2p/domain"
)

type OfferService interface {
	CreateOffer(ctx context.Context, token string, dto domain.CreateOfferDTO) (*domain.Offer, error)
	GetAllOffers(ctx context.Context) ([]domain.Offer, error)
	GetOfferByID(ctx context.Context, offerID int64) (*domain.Offer, error)
	GetAvailableOffers(ctx context.Context, filter domain.OfferFilter) ([]domain.Offer, error)
	GetOffersByUser(ctx context.Context, userID int64) ([]domain.Offer, error)
	CancelOffer(ctx context.Context, offerID int64) error
}
