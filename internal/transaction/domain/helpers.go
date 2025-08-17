package domain

import (
	"context"
	"fmt"

	txmodels "github.com/Vovarama1992/go-goblin/internal/transaction/models"
	txports "github.com/Vovarama1992/go-goblin/internal/transaction/ports"
	wmodels "github.com/Vovarama1992/go-goblin/internal/wallet/models"
)

// ---------- pure helpers (без зависимостей на Service) ----------

func inferDirection(rec txports.TransactionWithUsers, owned map[int64]struct{}) *txmodels.Direction {
	if rec.FromWalletID != nil {
		if _, ok := owned[*rec.FromWalletID]; ok {
			d := txmodels.DirectionOut
			return &d
		}
	}
	if rec.ToWalletID != nil {
		if _, ok := owned[*rec.ToWalletID]; ok {
			d := txmodels.DirectionIn
			return &d
		}
	}
	return nil
}

func toUserTransaction(rec txports.TransactionWithUsers, dir *txmodels.Direction) txmodels.UserTransaction {
	var txHashPtr *string
	if rec.TxHash != "" {
		txHashPtr = &rec.TxHash
	}
	item := txmodels.UserTransaction{
		ID:        rec.ID,
		TxHash:    txHashPtr,
		Type:      rec.Type,
		Status:    rec.Status,
		Amount:    rec.Amount,
		Currency:  rec.Currency,
		CreatedAt: rec.CreatedAt,
		UpdatedAt: rec.UpdatedAt,
		Direction: dir,
	}

	if dir != nil {
		switch *dir {
		case txmodels.DirectionOut:
			if rec.ToEmail != nil {
				item.RecipientEmail = rec.ToEmail
			} else if rec.ExternalAddr != nil {
				item.RecipientEmail = rec.ExternalAddr
				item.ExternalAddress = rec.ExternalAddr
			}
		case txmodels.DirectionIn:
			if rec.FromEmail != nil {
				item.SenderEmail = rec.FromEmail
			}
		}
	} else if rec.ExternalAddr != nil {
		item.ExternalAddress = rec.ExternalAddr
	}
	return item
}

// ---------- helpers, зависящие от Service ----------

func (s *Service) getSenderWallet(ctx context.Context, userID int64) (*wmodels.Wallet, error) {
	ws, err := s.wallet.GetWalletsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get wallets by user: %w", err)
	}
	if len(ws) == 0 {
		return nil, fmt.Errorf("user has no wallets")
	}
	return &ws[0], nil
}

func (s *Service) getRecipientWallet(ctx context.Context, email string) (*wmodels.Wallet, error) {
	ws, err := s.wallet.GetWalletsByUserEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get wallets by email: %w", err)
	}
	if len(ws) == 0 {
		return nil, fmt.Errorf("recipient wallet not found")
	}
	return &ws[0], nil
}

func (s *Service) availableUSDT(ctx context.Context, walletID int64) (float64, error) {
	onchain, err := s.wallet.CalculateUSDTOnChain(ctx, walletID)
	if err != nil {
		return 0, fmt.Errorf("calc usdt on-chain: %w", err)
	}
	frozen, err := s.wallet.GetUSDTFrozen(ctx, walletID)
	if err != nil {
		return 0, fmt.Errorf("get usdt frozen: %w", err)
	}
	return onchain - frozen, nil
}

func (s *Service) executeInternalTransfer(ctx context.Context, sender wmodels.Wallet, recipient wmodels.Wallet, amount float64) (*txmodels.TransferResult, error) {
	pk, err := s.wallet.GetDecryptedPrivateKey(ctx, sender.ID)
	if err != nil || pk == "" {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}
	res, err := s.tron.TransferUSDT(ctx, sender.Address, pk, recipient.Address, amount)
	if err != nil || res == nil {
		return &txmodels.TransferResult{TxHash: "", Status: "FAILED"}, nil
	}
	return res, nil
}

func (s *Service) persistInternalTx(ctx context.Context, fromID, toID int64, amount float64, res *txmodels.TransferResult) {
	_, _ = s.txRepo.CreateInternalTransfer(ctx, txmodels.Transaction{
		Type:         "INTERNAL",
		Currency:     "USDT",
		Amount:       amount,
		FromWalletID: &fromID,
		ToWalletID:   &toID,
		Status:       res.Status,
		TxHash:       res.TxHash,
	})
}

func (s *Service) persistExternalTx(ctx context.Context, fromID int64, externalAddr string, amount float64, res *txmodels.TransferResult) {
	ext := externalAddr
	_, _ = s.txRepo.CreateExternalTransfer(ctx, txmodels.Transaction{
		Type:         "EXTERNAL_OUTGOING",
		Currency:     "USDT",
		Amount:       amount,
		FromWalletID: &fromID,
		ExternalAddr: &ext,
		Status:       res.Status,
		TxHash:       res.TxHash,
	})
}
