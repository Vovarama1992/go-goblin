package ports

import "context"

type RateProvider interface {
	GetTRXtoUSDT(ctx context.Context) (float64, error)
}
