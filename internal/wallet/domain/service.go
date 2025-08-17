package domain

import (
	"context"
	"errors"
	"fmt"

	"github.com/Vovarama1992/go-goblin/internal/wallet/models"
	"github.com/Vovarama1992/go-goblin/internal/wallet/ports"
	"github.com/Vovarama1992/go-utils/logger"

	walletports "github.com/Vovarama1992/go-goblin/internal/wallet/ports"
)

type Service struct {
	repo   ports.WalletRepo
	tron   ports.TronClient
	crypto ports.Crypto
	log    logger.Logger
}

func NewService(r ports.WalletRepo, t ports.TronClient, c ports.Crypto, l logger.Logger) *Service {
	return &Service{repo: r, tron: t, crypto: c, log: l}
}

// createTronWallet(userId)
func (s *Service) CreateTronWallet(ctx context.Context, userID int64) (int64, string, error) {
	s.log.Log(logger.LogEntry{
		Level:   "info",
		Message: fmt.Sprintf("[CreateTronWallet] start for userID=%d", userID),
		Service: "wallet",
		Method:  "CreateTronWallet",
	})

	address, privateKey, err := s.tron.CreateAccount(ctx)
	if err != nil {
		s.log.Log(logger.LogEntry{Level: "error", Message: "[CreateTronWallet] tron.CreateAccount failed", Error: err, Service: "wallet", Method: "CreateTronWallet"})
		return 0, "", err
	}

	enc, err := s.crypto.EncryptPrivateKey(privateKey)
	if err != nil {
		s.log.Log(logger.LogEntry{Level: "error", Message: "[CreateTronWallet] encrypt pk failed", Error: err, Service: "wallet", Method: "CreateTronWallet"})
		return 0, "", err
	}

	walletID, err := s.repo.CreateWallet(ctx, userID, address, enc, "TRON")
	if err != nil {
		s.log.Log(logger.LogEntry{Level: "error", Message: "[CreateTronWallet] repo.CreateWallet failed", Error: err, Service: "wallet", Method: "CreateTronWallet"})
		return 0, "", err
	}

	if err := s.repo.InitUSDTWalletBalance(ctx, walletID); err != nil {
		s.log.Log(logger.LogEntry{Level: "error", Message: "[CreateTronWallet] repo.InitUSDTWalletBalance failed", Error: err, Service: "wallet", Method: "CreateTronWallet"})
		return 0, "", err
	}

	return walletID, address, nil
}

// getTRXBalance(walletAddress)
func (s *Service) GetTRXBalance(ctx context.Context, walletAddress string) (float64, error) {
	s.log.Log(logger.LogEntry{
		Level:   "info",
		Message: fmt.Sprintf("[GetTRXBalance] Запрос баланса TRX для адреса: %s", walletAddress),
		Service: "wallet",
		Method:  "GetTRXBalance",
	})

	f, err := s.tron.GetTRXBalance(ctx, walletAddress)
	if err != nil {
		s.log.Log(logger.LogEntry{
			Level:   "error",
			Message: fmt.Sprintf("[GetTRXBalance] Ошибка: %v", err),
			Service: "wallet",
			Method:  "GetTRXBalance",
		})
		return 0, err
	}

	return f, nil
}

// calculateUSDTBalance(walletId)
func (s *Service) CalculateUSDTBalance(ctx context.Context, walletID int64) (float64, error) {
	s.log.Log(logger.LogEntry{
		Level:   "info",
		Message: fmt.Sprintf("[CalculateUSDTBalance] Запрос баланса USDT для кошелька ID: %d", walletID),
		Service: "wallet",
		Method:  "CalculateUSDTBalance",
	})

	w, err := s.repo.GetWalletByID(ctx, walletID)
	if err != nil {
		return 0, err
	}
	if w == nil {
		return 0, errors.New("wallet not found")
	}
	return s.tron.GetUSDTBalance(ctx, w.Address)
}

// getUserWalletsWithBalances(userId)
func (s *Service) GetUserWalletsWithBalances(ctx context.Context, userID int64) ([]models.WalletWithBalances, error) {
	s.log.Log(logger.LogEntry{
		Level:   "info",
		Message: fmt.Sprintf("[GetUserWalletsWithBalances] Запрос кошельков с балансами для пользователя ID: %d", userID),
		Service: "wallet",
		Method:  "GetUserWalletsWithBalances",
	})

	ws, err := s.repo.GetWalletsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(ws) == 0 {
		return nil, fmt.Errorf("no wallets for user %d", userID)
	}

	out := make([]models.WalletWithBalances, 0, len(ws))
	for _, w := range ws {
		trxF, err := s.tron.GetTRXBalance(ctx, w.Address)
		if err != nil {
			return nil, fmt.Errorf("trx balance %s: %w", w.Address, err)
		}
		usdtF, err := s.tron.GetUSDTBalance(ctx, w.Address)
		if err != nil {
			return nil, fmt.Errorf("usdt balance %s: %w", w.Address, err)
		}
		out = append(out, models.WalletWithBalances{
			Wallet: w,
			TRX:    trxF,
			USDT:   usdtF,
		})
	}
	return out, nil
}

// getWalletBalance(id)
type WalletBalanceView struct {
	TRX  string
	USDT float64
}

func (s *Service) GetWalletBalance(ctx context.Context, id int64) (float64, float64, error) {
	s.log.Log(logger.LogEntry{
		Level:   "info",
		Message: fmt.Sprintf("[GetWalletBalance] Запрос баланса для кошелька ID: %d", id),
		Service: "wallet",
		Method:  "GetWalletBalance",
	})

	w, err := s.repo.GetWalletByID(ctx, id)
	if err != nil {
		return 0, 0, err
	}
	if w == nil {
		return 0, 0, errors.New("wallet not found")
	}

	trx, err := s.tron.GetTRXBalance(ctx, w.Address)
	if err != nil {
		return 0, 0, err
	}

	usdt, err := s.tron.GetUSDTBalance(ctx, w.Address)
	if err != nil {
		return 0, 0, err
	}

	return trx, usdt, nil
}

func (s *Service) GetWalletsByUserID(ctx context.Context, userID int64) ([]models.Wallet, error) {
	s.log.Log(logger.LogEntry{
		Level:   "info",
		Message: fmt.Sprintf("[GetWalletsByUserID] Запрос списка кошельков для пользователя ID: %d", userID),
		Service: "wallet",
		Method:  "GetWalletsByUserID",
	})

	return s.repo.GetWalletsByUserID(ctx, userID)
}

// CalculateUSDTOnChain — требуемый методом интерфейса алиас на CalculateUSDTBalance
func (s *Service) CalculateUSDTOnChain(ctx context.Context, walletID int64) (float64, error) {
	return s.CalculateUSDTBalance(ctx, walletID)
}

func (s *Service) GetWalletsByUserEmail(ctx context.Context, email string) ([]models.Wallet, error) {
	return s.repo.GetWalletsByUserEmail(ctx, email) // repo-метод обязателен
}

// GetDecryptedPrivateKey — нужен для подписи транзакции отправителя.
func (s *Service) GetDecryptedPrivateKey(ctx context.Context, walletID int64) (string, error) {
	w, err := s.repo.GetWalletByID(ctx, walletID)
	if err != nil {
		return "", err
	}
	if w == nil {
		return "", errors.New("wallet not found")
	}
	if w.EncryptedPrivateKey == nil || *w.EncryptedPrivateKey == "" {
		return "", errors.New("encrypted private key is empty")
	}
	pk, err := s.crypto.DecryptPrivateKey(*w.EncryptedPrivateKey)
	if err != nil {
		return "", fmt.Errorf("decrypt private key: %w", err)
	}
	return pk, nil
}

// GetUSDTFrozen — нужен для расчёта доступного баланса (USDT_onchain − frozen).
func (s *Service) GetUSDTFrozen(ctx context.Context, walletID int64) (float64, error) {
	_, frozen, err := s.repo.GetUSDTBalanceFromDB(ctx, walletID)
	if err != nil {
		return 0, err
	}
	return frozen, nil
}

func (s *Service) GetWalletByID(ctx context.Context, walletID int64) (*models.Wallet, error) {
	s.log.Log(logger.LogEntry{
		Level:   "info",
		Message: fmt.Sprintf("[GetWalletByID] Запрос кошелька ID: %d", walletID),
		Service: "wallet",
		Method:  "GetWalletByID",
	})

	w, err := s.repo.GetWalletByID(ctx, walletID)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, errors.New("wallet not found")
	}
	return w, nil
}

var _ walletports.Service = (*Service)(nil)
