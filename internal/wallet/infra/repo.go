package infra

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Vovarama1992/go-goblin/internal/wallet/models"
	"github.com/Vovarama1992/go-goblin/internal/wallet/ports"
	"github.com/sony/gobreaker"
)

type Repo struct {
	db      *sql.DB
	breaker *gobreaker.CircuitBreaker
}

func NewRepo(db *sql.DB, br *gobreaker.CircuitBreaker) *Repo {
	return &Repo{db: db, breaker: br}
}

func (r *Repo) CreateWallet(ctx context.Context, userID int64, address, encryptedPK, blockchain string) (int64, error) {
	var id int64
	_, err := r.breaker.Execute(func() (any, error) {
		return nil, r.db.QueryRowContext(ctx,
			`INSERT INTO "Wallet"(user_id, address, private_key, blockchain, created_at)
			 VALUES ($1,$2,$3,$4, NOW())
			 RETURNING id`,
			userID, address, encryptedPK, blockchain,
		).Scan(&id)
	})
	return id, err
}

func (r *Repo) InitUSDTWalletBalance(ctx context.Context, walletID int64) error {
	_, err := r.breaker.Execute(func() (any, error) {
		_, e := r.db.ExecContext(ctx,
			`INSERT INTO "WalletBalance"(wallet_id, currency, balance, frozen, updated_at)
			 VALUES ($1,'USDT',0,0,NOW())`,
			walletID,
		)
		return nil, e
	})
	return err
}

func (r *Repo) GetWalletByID(ctx context.Context, id int64) (*models.Wallet, error) {
	var w models.Wallet
	_, err := r.breaker.Execute(func() (any, error) {
		return nil, r.db.QueryRowContext(ctx,
			`SELECT id, user_id, address, private_key, blockchain, created_at, updated_at
			 FROM "Wallet" WHERE id=$1`,
			id,
		).Scan(&w.ID, &w.UserID, &w.Address, &w.EncryptedPrivateKey, &w.Blockchain, &w.CreatedAt, &w.UpdatedAt)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &w, err
}

func (r *Repo) GetWalletsByUserID(ctx context.Context, userID int64) ([]models.Wallet, error) {
	rowsAny, err := r.breaker.Execute(func() (any, error) {
		return r.db.QueryContext(ctx,
			`SELECT id, user_id, address, private_key, blockchain, created_at, updated_at
			 FROM "Wallet" WHERE user_id=$1`,
			userID,
		)
	})
	if err != nil {
		return nil, err
	}
	rows := rowsAny.(*sql.Rows)
	defer rows.Close()

	var out []models.Wallet
	for rows.Next() {
		var w models.Wallet
		if err := rows.Scan(&w.ID, &w.UserID, &w.Address, &w.EncryptedPrivateKey, &w.Blockchain, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (r *Repo) GetUSDTBalanceFromDB(ctx context.Context, walletID int64) (balance float64, frozen float64, err error) {
	_, err = r.breaker.Execute(func() (any, error) {
		return nil, r.db.QueryRowContext(ctx,
			`SELECT balance, frozen
			 FROM "WalletBalance"
			 WHERE wallet_id=$1 AND currency='USDT'`,
			walletID,
		).Scan(&balance, &frozen)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, nil
	}
	return balance, frozen, err
}

func (r *Repo) UpsertUSDTBalance(ctx context.Context, walletID int64, balance float64, frozen float64) error {
	// update → if no rows, insert
	_, err := r.breaker.Execute(func() (any, error) {
		res, e := r.db.ExecContext(ctx,
			`UPDATE "WalletBalance"
			 SET balance=$2, frozen=$3, updated_at=NOW()
			 WHERE wallet_id=$1 AND currency='USDT'`,
			walletID, balance, frozen,
		)
		if e != nil {
			return nil, e
		}
		aff, e := res.RowsAffected()
		if e != nil {
			return nil, e
		}
		if aff == 0 {
			_, e = r.db.ExecContext(ctx,
				`INSERT INTO "WalletBalance"(wallet_id, currency, balance, frozen, updated_at)
				 VALUES ($1,'USDT',$2,$3,NOW())`,
				walletID, balance, frozen,
			)
			if e != nil {
				return nil, e
			}
		}
		return nil, nil
	})
	return err
}

func (r *Repo) GetWalletsByUserEmail(ctx context.Context, email string) ([]models.Wallet, error) {
	rowsAny, err := r.breaker.Execute(func() (any, error) {
		return r.db.QueryContext(ctx,
			`SELECT w.id, w.user_id, w.address, w.private_key, w.blockchain, w.created_at, w.updated_at
			 FROM "Wallet" w
			 JOIN "User" u ON w.user_id = u.id
			 WHERE u.email = $1`,
			email,
		)
	})
	if err != nil {
		return nil, err
	}
	rows := rowsAny.(*sql.Rows)
	defer rows.Close()

	var out []models.Wallet
	for rows.Next() {
		var w models.Wallet
		if err := rows.Scan(&w.ID, &w.UserID, &w.Address, &w.EncryptedPrivateKey, &w.Blockchain, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

var _ ports.WalletRepo = (*Repo)(nil)
