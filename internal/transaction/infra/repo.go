package infra

import (
	"context"

	"github.com/Vovarama1992/go-goblin/internal/transaction/models"
	"github.com/Vovarama1992/go-goblin/internal/transaction/ports"

	"github.com/jackc/pgx/v5/pgxpool"
)

type transactionRepo struct {
	db *pgxpool.Pool
}

func NewTransactionRepo(db *pgxpool.Pool) ports.TransactionRepo {
	return &transactionRepo{db: db}
}

func (r *transactionRepo) CreateInternalTransfer(ctx context.Context, tx models.Transaction) (int64, error) {
	const q = `
		INSERT INTO transactions (type, from_addr, to_addr, amount, currency, tx_hash, created_at)
		VALUES ('INTERNAL', $1, $2, $3, $4, $5, NOW())
		RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, q,
		tx.FromAddr,
		tx.ToAddr,
		tx.Amount,
		tx.Currency,
		tx.TxHash,
	).Scan(&id)
	return id, err
}

func (r *transactionRepo) CreateExternalTransfer(ctx context.Context, tx models.Transaction) (int64, error) {
	const q = `
		INSERT INTO transactions (type, from_addr, to_addr, amount, currency, tx_hash, created_at)
		VALUES ('EXTERNAL_OUTGOING', $1, $2, $3, $4, $5, NOW())
		RETURNING id
	`
	var id int64
	err := r.db.QueryRow(ctx, q,
		tx.FromAddr,
		tx.ToAddr,
		tx.Amount,
		tx.Currency,
		tx.TxHash,
	).Scan(&id)
	return id, err
}
