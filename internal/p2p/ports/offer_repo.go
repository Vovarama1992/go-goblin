package ports

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/p2p/domain"
)

type OfferRepo interface {
	// Создать оффер + связать с методами оплаты
	Create(ctx context.Context, offer *domain.Offer, paymentMethodIDs []int64) (*domain.Offer, error)

	// Получить оффер по ID
	GetByID(ctx context.Context, id int64) (*domain.Offer, error)

	// Получить все активные офферы (без сделки)
	GetAll(ctx context.Context) ([]domain.Offer, error)

	// Получить список офферов по фильтру (тип, валюта, сумма, метод оплаты)
	ListAvailable(ctx context.Context, filter domain.OfferFilter) ([]domain.Offer, error)

	// Получить все офферы пользователя
	ListByUser(ctx context.Context, userID int64) ([]domain.Offer, error)

	// Отменить оффер
	Cancel(ctx context.Context, id int64) error

	// Проверить, есть ли связанная сделка
	HasDeal(ctx context.Context, offerID int64) (bool, error)

	// Заморозить USDT на кошельке
	FreezeUSDT(ctx context.Context, walletID int64, amount float64) error
}
