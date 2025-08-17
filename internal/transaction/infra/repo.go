package infra

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"

	tmodels "github.com/Vovarama1992/go-goblin/internal/transaction/models"
	tports "github.com/Vovarama1992/go-goblin/internal/transaction/ports"
)

type transactionRepo struct {
	db *sql.DB
}

func NewTransactionRepo(db *sql.DB) tports.TransactionRepo {
	return &transactionRepo{db: db}
}

func (r *transactionRepo) CreateInternalTransfer(ctx context.Context, tx tmodels.Transaction) (int64, error) {
	if tx.FromWalletID == nil || tx.ToWalletID == nil {
		return 0, errors.New("CreateInternalTransfer: from_wallet_id/to_wallet_id required")
	}
	const q = `
INSERT INTO "Transaction"
  (type, currency, amount, from_wallet_id, to_wallet_id, status, tx_hash, created_at)
VALUES
  ($1,   $2,       $3,     $4,            $5,          $6,     $7,     NOW())
RETURNING id
`
	var id int64
	err := r.db.QueryRowContext(ctx, q,
		tx.Type,
		tx.Currency,
		tx.Amount,
		*tx.FromWalletID,
		*tx.ToWalletID,
		tx.Status,
		tx.TxHash,
	).Scan(&id)
	return id, err
}

func (r *transactionRepo) CreateExternalTransfer(ctx context.Context, tx tmodels.Transaction) (int64, error) {
	if tx.FromWalletID == nil {
		return 0, errors.New("CreateExternalTransfer: from_wallet_id required")
	}
	if tx.ExternalAddr == nil || *tx.ExternalAddr == "" {
		return 0, errors.New("CreateExternalTransfer: external_address required")
	}
	const q = `
INSERT INTO "Transaction"
  (type, currency, amount, from_wallet_id, external_address, status, tx_hash, created_at)
VALUES
  ($1,   $2,       $3,     $4,            $5,             $6,     $7,     NOW())
RETURNING id
`
	var id int64
	err := r.db.QueryRowContext(ctx, q,
		tx.Type,
		tx.Currency,
		tx.Amount,
		*tx.FromWalletID,
		*tx.ExternalAddr,
		tx.Status,
		tx.TxHash,
	).Scan(&id)
	return id, err
}

func (r *transactionRepo) ListByWalletIDs(ctx context.Context, walletIDs []int64) ([]tports.TransactionWithUsers, error) {
	if len(walletIDs) == 0 {
		return []tports.TransactionWithUsers{}, nil
	}
	const q = `
SELECT
  t.id, t.type, t.currency, t.amount,
  t.from_wallet_id, t.to_wallet_id, t.external_address,
  t.status, t.tx_hash, t.created_at, t.updated_at,
  uf.email AS from_email,
  ut.email AS to_email
FROM "Transaction" t
LEFT JOIN "Wallet" wf ON wf.id = t.from_wallet_id
LEFT JOIN "User"  uf ON uf.id = wf.user_id
LEFT JOIN "Wallet" wt ON wt.id = t.to_wallet_id
LEFT JOIN "User"  ut ON ut.id = wt.user_id
WHERE t.from_wallet_id = ANY($1::int[]) OR t.to_wallet_id = ANY($1::int[])
ORDER BY t.created_at DESC
`
	rows, err := r.db.QueryContext(ctx, q, pq.Array(walletIDs)) // важно обернуть массив
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []tports.TransactionWithUsers
	for rows.Next() {
		var rec tports.TransactionWithUsers
		var fromID, toID *int64
		var extAddr *string
		err = rows.Scan(
			&rec.ID, &rec.Type, &rec.Currency, &rec.Amount,
			&fromID, &toID, &extAddr,
			&rec.Status, &rec.TxHash, &rec.CreatedAt, &rec.UpdatedAt,
			&rec.FromEmail, &rec.ToEmail,
		)
		if err != nil {
			return nil, err
		}
		rec.FromWalletID = fromID
		rec.ToWalletID = toID
		rec.ExternalAddr = extAddr
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *transactionRepo) FindByID(ctx context.Context, id int64) (*tmodels.Transaction, error) {
	const q = `
SELECT id, type, currency, amount,
       from_wallet_id, to_wallet_id, external_address,
       status, tx_hash, created_at, updated_at
FROM "Transaction"
WHERE id = $1
`
	var rec tmodels.Transaction
	var fromID, toID *int64
	var extAddr *string

	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&rec.ID, &rec.Type, &rec.Currency, &rec.Amount,
		&fromID, &toID, &extAddr,
		&rec.Status, &rec.TxHash, &rec.CreatedAt, &rec.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	rec.FromWalletID = fromID
	rec.ToWalletID = toID
	rec.ExternalAddr = extAddr

	return &rec, nil
}
