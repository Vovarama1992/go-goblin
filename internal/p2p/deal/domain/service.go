package domain

import (
	"context"
	"errors"

	authports "github.com/Vovarama1992/go-goblin/internal/auth/ports"
	p2pdomain "github.com/Vovarama1992/go-goblin/internal/p2p/domain"
	p2pports "github.com/Vovarama1992/go-goblin/internal/p2p/ports"
	txports "github.com/Vovarama1992/go-goblin/internal/transaction/ports"
)

var (
	ErrOfferNotFoundOrInactive = errors.New("offer not found or inactive")
	ErrOfferAlreadyTaken       = errors.New("offer already taken")
	ErrSelfDealForbidden       = errors.New("cannot take own offer")
	ErrNotParticipant          = errors.New("no access: not a participant")
	ErrOnlyResponderCanMark    = errors.New("only responder can mark as paid")
	ErrOnlyOwnerCanConfirm     = errors.New("only offer owner can confirm")
	ErrDealNotFound            = errors.New("deal not found")
	ErrDealNotConfirmed        = errors.New("deal is not confirmed")
	ErrDealAlreadyFinished     = errors.New("deal already finished")
	ErrTransferFailed          = errors.New("transfer failed")
)

type dealService struct {
	repo      p2pports.DealRepo     // хранение/проверки по Deal (+ unfreeze)
	offersvc  p2pports.OfferService // читаем оффер и его владельца/статус
	auth      authports.Service
	txService txports.Service
}

func NewDealService(repo p2pports.DealRepo, offersvc p2pports.OfferService, auth authports.Service, txSvc txports.Service) p2pports.DealService {
	return &dealService{repo: repo, offersvc: offersvc, auth: auth, txService: txSvc}
}

// CreateDeal: оффер должен быть ACTIVE, без связанной сделки, не свой
func (s *dealService) CreateDeal(ctx context.Context, token string, dto p2pdomain.CreateDealDTO) (*p2pdomain.Deal, error) {
	userID, err := s.auth.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	off, err := s.offersvc.GetOfferByID(ctx, dto.OfferID)
	if err != nil || off == nil || off.Status != p2pdomain.OfferStatusActive {
		return nil, ErrOfferNotFoundOrInactive
	}
	if off.UserID == userID {
		return nil, ErrSelfDealForbidden
	}

	taken, err := s.repo.IsOfferTaken(ctx, dto.OfferID)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, ErrOfferAlreadyTaken
	}

	return s.repo.Create(ctx, dto.OfferID, userID)
}

func (s *dealService) MarkPaid(ctx context.Context, token string, dealID int64) (*p2pdomain.Deal, error) {
	userID, err := s.auth.ValidateToken(token)
	if err != nil {
		return nil, err
	}
	d, err := s.repo.GetByID(ctx, dealID)
	if err != nil || d == nil {
		return nil, ErrDealNotFound
	}
	if d.ResponderID != userID {
		return nil, ErrOnlyResponderCanMark
	}
	if err := s.repo.UpdateStatus(ctx, dealID, p2pdomain.DealStatusPaid); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, dealID)
}

func (s *dealService) ConfirmPayment(ctx context.Context, token string, dealID int64) (*p2pdomain.ConfirmResult, error) {
	userID, err := s.auth.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	wo, err := s.repo.GetWithOffer(ctx, dealID)
	if err != nil || wo == nil {
		return nil, ErrDealNotFound
	}
	if wo.Offer.UserID != userID {
		return nil, ErrOnlyOwnerCanConfirm
	}

	if err := s.repo.UpdateStatus(ctx, dealID, p2pdomain.DealStatusConfirmed); err != nil {
		return nil, err
	}

	trRes, err := s.txService.InternalTransfer(ctx, token, struct {
		RecipientEmail string  `json:"recipient_email"`
		Amount         float64 `json:"amount"`
	}{
		RecipientEmail: wo.Offer.UserEmail,
		Amount:         wo.Offer.Amount,
	})
	if err != nil || trRes == nil || trRes.Status != "COMPLETED" {
		return nil, ErrTransferFailed
	}

	if err := s.repo.UnfreezeUSDTByUser(ctx, wo.Offer.UserID, wo.Offer.Amount); err != nil {
		return nil, err
	}

	txHash := &trRes.TxHash // trRes.TxHash == string → берём адрес
	fee := trRes.FeeInUSDT  // правильное имя поля

	return &p2pdomain.ConfirmResult{
		Message:        "deal confirmed, USDT transferred, frozen released",
		TxHash:         txHash,
		Status:         trRes.Status,
		FeeInUSDT:      fee,
		UnfrozenAmount: wo.Offer.Amount,
	}, nil
}

func (s *dealService) CancelConfirmation(ctx context.Context, token string, dealID int64) (*p2pdomain.Deal, error) {
	userID, err := s.auth.ValidateToken(token)
	if err != nil {
		return nil, err
	}
	wo, err := s.repo.GetWithOffer(ctx, dealID)
	if err != nil || wo == nil {
		return nil, ErrDealNotFound
	}
	if wo.Offer.UserID != userID {
		return nil, ErrOnlyOwnerCanConfirm
	}
	if wo.Status != p2pdomain.DealStatusConfirmed {
		return nil, ErrDealNotConfirmed
	}
	if err := s.repo.UpdateStatus(ctx, dealID, p2pdomain.DealStatusPaid); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, dealID)
}

func (s *dealService) CancelDeal(ctx context.Context, token string, dealID int64) (*p2pdomain.Deal, error) {
	userID, err := s.auth.ValidateToken(token)
	if err != nil {
		return nil, err
	}
	d, err := s.repo.GetByID(ctx, dealID)
	if err != nil || d == nil {
		return nil, ErrDealNotFound
	}
	isPart, err := s.repo.IsParticipant(ctx, dealID, userID)
	if err != nil {
		return nil, err
	}
	if !isPart {
		return nil, ErrNotParticipant
	}
	if d.Status == p2pdomain.DealStatusConfirmed {
		return nil, ErrDealAlreadyFinished
	}
	if err := s.repo.UpdateStatus(ctx, dealID, p2pdomain.DealStatusCancelled); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, dealID)
}

func (s *dealService) OpenDispute(ctx context.Context, token string, dealID int64) (*p2pdomain.Deal, error) {
	userID, err := s.auth.ValidateToken(token)
	if err != nil {
		return nil, err
	}
	isPart, err := s.repo.IsParticipant(ctx, dealID, userID)
	if err != nil {
		return nil, err
	}
	if !isPart {
		return nil, ErrNotParticipant
	}
	if err := s.repo.UpdateStatus(ctx, dealID, p2pdomain.DealStatusDispute); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, dealID)
}
