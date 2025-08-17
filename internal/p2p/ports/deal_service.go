package ports

import (
	"context"

	p2pdomain "github.com/Vovarama1992/go-goblin/internal/p2p/domain"
)

type DealService interface {
	CreateDeal(ctx context.Context, token string, dto p2pdomain.CreateDealDTO) (*p2pdomain.Deal, error)
	MarkPaid(ctx context.Context, token string, dealID int64) (*p2pdomain.Deal, error)
	ConfirmPayment(ctx context.Context, token string, dealID int64) (*p2pdomain.ConfirmResult, error)
	CancelConfirmation(ctx context.Context, token string, dealID int64) (*p2pdomain.Deal, error)
	CancelDeal(ctx context.Context, token string, dealID int64) (*p2pdomain.Deal, error)
	OpenDispute(ctx context.Context, token string, dealID int64) (*p2pdomain.Deal, error)
}
