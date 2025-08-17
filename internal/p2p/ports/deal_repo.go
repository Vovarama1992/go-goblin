package ports

import (
	"context"

	p2pdomain "github.com/Vovarama1992/go-goblin/internal/p2p/domain"
)

type DealRepo interface {
	Create(ctx context.Context, offerID, responderID int64) (*p2pdomain.Deal, error)
	GetByID(ctx context.Context, dealID int64) (*p2pdomain.Deal, error)
	// для операций, где нужно знать владельца оффера, его email и сумму
	GetWithOffer(ctx context.Context, dealID int64) (*p2pdomain.DealWithOffer, error)
	UpdateStatus(ctx context.Context, dealID int64, status p2pdomain.DealStatus) error

	// проверки/инварианты
	IsOfferTaken(ctx context.Context, offerID int64) (bool, error)
	IsOfferActive(ctx context.Context, offerID int64) (bool, error)
	IsParticipant(ctx context.Context, dealID, userID int64) (bool, error)

	// разморозка USDT после подтверждения
	UnfreezeUSDTByUser(ctx context.Context, userID int64, amount float64) error
}
