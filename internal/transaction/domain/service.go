package domain

import (
	"context"
	"errors"
	"fmt"
	"time"

	authports "github.com/Vovarama1992/go-goblin/internal/auth/ports"
	txmodels "github.com/Vovarama1992/go-goblin/internal/transaction/models"
	txports "github.com/Vovarama1992/go-goblin/internal/transaction/ports"
	walletports "github.com/Vovarama1992/go-goblin/internal/wallet/ports"
)

type Config struct {
	ExternalAmountLimit float64
}

type Service struct {
	auth   authports.Service
	wallet walletports.Service
	tron   txports.TronClient
	txRepo txports.TransactionRepo
	rates  txports.RateProvider
	cfg    Config
}

func NewService(
	auth authports.Service,
	wallet walletports.Service,
	tron txports.TronClient,
	txRepo txports.TransactionRepo,
	rates txports.RateProvider,
	cfg Config,
) (txports.Service, error) {
	if auth == nil {
		return nil, errors.New("auth is nil")
	}
	if wallet == nil {
		return nil, errors.New("wallet is nil")
	}
	if tron == nil {
		return nil, errors.New("tron is nil")
	}
	if txRepo == nil {
		return nil, errors.New("txRepo is nil")
	}
	if rates == nil {
		return nil, errors.New("rates is nil")
	}

	return &Service{
		auth:   auth,
		wallet: wallet,
		tron:   tron,
		txRepo: txRepo,
		rates:  rates,
		cfg:    cfg,
	}, nil
}

func (s *Service) GetBalanceForCurrentUser(ctx context.Context, token string) (*txmodels.BalanceResponse, error) {
	userID, err := s.auth.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("validate token: %w", err)
	}

	ws, err := s.wallet.GetUserWalletsWithBalances(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get wallets with balances: %w", err)
	}
	if len(ws) == 0 {
		return nil, fmt.Errorf("user has no wallets")
	}

	w := ws[0]

	return &txmodels.BalanceResponse{
		Address:     w.Address,
		TRXBalance:  w.TRX,
		USDTBalance: w.USDT,
	}, nil
}

func (s *Service) CheckTransactionStatus(ctx context.Context, txid string) (*txmodels.TxStatusOnChain, error) {
	info, err := s.tron.GetTransactionInfo(ctx, txid)
	if err != nil {
		return nil, fmt.Errorf("tron get tx info: %w", err)
	}
	if info == nil {
		return nil, nil // аналог Nest: возвращал null, если не нашли
	}

	return &txmodels.TxStatusOnChain{
		TxID:             info.TxID,
		Status:           info.Status,
		BlockNumber:      info.BlockNumber,
		BlockTimestampMs: info.BlockTimestamp, // если у тебя тут секунды — приведи как надо
		FeeInTRX:         info.FeeInTRX,
		EnergyUsageTotal: info.EnergyUsed,
	}, nil
}

func (s *Service) GetUserTransactions(ctx context.Context, token string) ([]txmodels.UserTransaction, error) {
	userID, err := s.auth.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("validate token: %w", err)
	}

	// мои кошельки → ids + множество для быстрого contains
	ws, err := s.wallet.GetWalletsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get wallets by user: %w", err)
	}
	if len(ws) == 0 {
		return []txmodels.UserTransaction{}, nil
	}
	ids := make([]int64, 0, len(ws))
	owned := make(map[int64]struct{}, len(ws))
	for _, w := range ws {
		ids = append(ids, w.ID)
		owned[w.ID] = struct{}{}
	}

	// транзакции с e-mail'ами (если есть)
	rows, err := s.txRepo.ListByWalletIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}

	out := make([]txmodels.UserTransaction, 0, len(rows))
	for _, rec := range rows {
		dir := inferDirection(rec, owned)
		out = append(out, toUserTransaction(rec, dir))
	}
	return out, nil
}

func (s *Service) InternalTransfer(ctx context.Context, token string, req txmodels.InternalTransferRequest) (*txmodels.TransferResult, error) {
	// auth
	userID, err := s.auth.ValidateToken(token)
	if err != nil {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}

	// sender
	sender, err := s.getSenderWallet(ctx, userID)
	if err != nil {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}

	// balance check
	avail, err := s.availableUSDT(ctx, sender.ID)
	if err != nil || avail < req.Amount {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}

	// recipient
	recipient, err := s.getRecipientWallet(ctx, req.RecipientEmail)
	if err != nil {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}

	// on-chain
	res, err := s.executeInternalTransfer(ctx, *sender, *recipient, req.Amount)
	if err != nil || res.Status != "COMPLETED" {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}

	// persist (best-effort)
	s.persistInternalTx(ctx, sender.ID, recipient.ID, req.Amount, res)

	return res, nil
}

func (s *Service) ExternalTransfer(ctx context.Context, token string, req txmodels.ExternalTransferRequest) (*txmodels.TransferResult, error) {
	// 0) бизнес-лимит на сумму (как в Nest)
	if s.cfg.ExternalAmountLimit > 0 && req.Amount > s.cfg.ExternalAmountLimit {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}

	// 1) auth
	userID, err := s.auth.ValidateToken(token)
	if err != nil {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}

	// 2) sender wallet (берём первый)
	sender, err := s.getSenderWallet(ctx, userID)
	if err != nil {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}

	// 3) баланс (доступный = on-chain − frozen)
	avail, err := s.availableUSDT(ctx, sender.ID)
	if err != nil || avail < req.Amount {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}

	// 4) ончейн-перевод
	pk, err := s.wallet.GetDecryptedPrivateKey(ctx, sender.ID)
	if err != nil || pk == "" {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}
	res, err := s.tron.TransferUSDT(ctx, sender.Address, pk, req.ExternalAddress, req.Amount)
	if err != nil || res == nil {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}

	// 5) сохраняем запись (внешний исходящий) — независимо от статуса, как в Nest
	s.persistExternalTx(ctx, sender.ID, req.ExternalAddress, req.Amount, res)

	return res, nil
}

func (s *Service) GetTransactionStatus(ctx context.Context, transactionRecordID int64) (*txmodels.TransactionRecordStatus, error) {
	tx, err := s.txRepo.FindByID(ctx, transactionRecordID)
	if err != nil {
		return nil, fmt.Errorf("find transaction by id: %w", err)
	}
	if tx == nil {
		return nil, fmt.Errorf("transaction not found")
	}

	var updated time.Time
	if tx.UpdatedAt != nil {
		updated = *tx.UpdatedAt
	}

	return &txmodels.TransactionRecordStatus{
		ID:        tx.ID,
		Status:    tx.Status,
		Currency:  tx.Currency,
		Amount:    tx.Amount,
		CreatedAt: tx.CreatedAt,
		UpdatedAt: updated,
	}, nil
}

func (s *Service) CalculateTransactionFee(ctx context.Context, fromWalletID int64, amount float64) (*txmodels.FeeEstimate, error) {
	w, err := s.wallet.GetWalletByID(ctx, fromWalletID)
	if err != nil {
		return nil, fmt.Errorf("get wallet by id: %w", err)
	}
	if w == nil {
		return nil, fmt.Errorf("wallet not found")
	}

	feeTRX, err := s.tron.SimulateTransferFee(ctx, w.Address, amount)
	if err != nil {
		return nil, fmt.Errorf("simulate transfer fee: %w", err)
	}

	return &txmodels.FeeEstimate{FeeInTRX: feeTRX}, nil
}
