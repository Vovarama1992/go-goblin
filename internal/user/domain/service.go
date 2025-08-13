package domain

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/user/models"
	"github.com/Vovarama1992/go-goblin/internal/user/ports"
	walletModels "github.com/Vovarama1992/go-goblin/internal/wallet/models"
	walletPorts "github.com/Vovarama1992/go-goblin/internal/wallet/ports"
)

type Service struct {
	repo          ports.UserRepo
	walletService walletPorts.Service
}

func NewService(r ports.UserRepo, w walletPorts.Service) *Service {
	return &Service{
		repo:          r,
		walletService: w,
	}
}

func (s *Service) GetByID(ctx context.Context, id int64) (*models.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return s.repo.GetByEmail(ctx, email)
}

func (s *Service) Create(ctx context.Context, email, hashedPassword, name string) (int64, error) {
	return s.repo.Create(ctx, email, hashedPassword, name)
}

func (s *Service) GetUserWithWallets(ctx context.Context, id int64) (*models.User, []walletModels.Wallet, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil || user == nil {
		return nil, nil, err
	}

	wallets, err := s.walletService.GetWalletsByUserID(ctx, id)
	if err != nil {
		return user, nil, err
	}

	return user, wallets, nil
}

var _ ports.UserService = (*Service)(nil)
