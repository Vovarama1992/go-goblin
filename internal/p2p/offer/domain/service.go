package usecase

import (
	"context"
	"errors"

	authports "github.com/Vovarama1992/go-goblin/internal/auth/ports"
	"github.com/Vovarama1992/go-goblin/internal/p2p/domain"
	"github.com/Vovarama1992/go-goblin/internal/p2p/ports"
	walletports "github.com/Vovarama1992/go-goblin/internal/wallet/ports"
)

type offerService struct {
	repo   ports.OfferRepo
	auth   authports.Service   // auth
	wallet walletports.Service // wallet
}

func NewOfferService(repo ports.OfferRepo, auth authports.Service, wallet walletports.Service) ports.OfferService {
	return &offerService{repo: repo, auth: auth, wallet: wallet}
}

func (s *offerService) CreateOffer(ctx context.Context, token string, dto domain.CreateOfferDTO) (*domain.Offer, error) {
	userID, err := s.auth.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	offer := &domain.Offer{
		UserID:   userID,
		Type:     dto.Type,
		Amount:   dto.Amount,
		Price:    dto.Price,
		Currency: dto.Currency,
		Status:   domain.OfferStatusActive,
	}

	// если SELL → проверяем и замораживаем USDT
	if dto.Type == domain.OfferTypeSell {
		// считаем баланс
		total, err := s.wallet.CalculateUSDTOnChain(ctx, dto.PaymentMethodIDs[0]) // TODO: уточнить walletID
		if err != nil {
			return nil, err
		}
		frozen, err := s.wallet.GetUSDTFrozen(ctx, dto.PaymentMethodIDs[0])
		if err != nil {
			return nil, err
		}
		if total-frozen < dto.Amount {
			return nil, errors.New("insufficient USDT balance")
		}
		if err := s.repo.FreezeUSDT(ctx, dto.PaymentMethodIDs[0], dto.Amount); err != nil {
			return nil, err
		}
	}

	return s.repo.Create(ctx, offer, dto.PaymentMethodIDs)
}

func (s *offerService) GetAllOffers(ctx context.Context) ([]domain.Offer, error) {
	return s.repo.GetAll(ctx)
}

func (s *offerService) GetOfferByID(ctx context.Context, id int64) (*domain.Offer, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *offerService) GetAvailableOffers(ctx context.Context, f domain.OfferFilter) ([]domain.Offer, error) {
	return s.repo.ListAvailable(ctx, f)
}

func (s *offerService) GetOffersByUser(ctx context.Context, userID int64) ([]domain.Offer, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *offerService) CancelOffer(ctx context.Context, id int64) error {
	offer, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if offer.Status != domain.OfferStatusActive {
		return errors.New("offer not active")
	}
	hasDeal, err := s.repo.HasDeal(ctx, id)
	if err != nil {
		return err
	}
	if hasDeal {
		return errors.New("offer already in deal")
	}
	return s.repo.Cancel(ctx, id)
}
