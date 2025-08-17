package infra

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	p2pdomain "github.com/Vovarama1992/go-goblin/internal/p2p/domain"
	p2pports "github.com/Vovarama1992/go-goblin/internal/p2p/ports"
)

type dealRepo struct {
	db *sql.DB
}

func NewDealRepo(db *sql.DB) p2pports.DealRepo {
	return &dealRepo{db: db}
}

func (r *dealRepo) Create(ctx context.Context, offerID, responderID int64) (*p2pdomain.Deal, error) {
	const q = `
INSERT INTO "Deal" (offer_id, responder_id, status, created_at)
VALUES ($1, $2, 'CREATED', NOW())
RETURNING id, status, created_at, updated_at
`
	var d p2pdomain.Deal
	d.OfferID = offerID
	d.ResponderID = responderID
	err := r.db.QueryRowContext(ctx, q, offerID, responderID).Scan(
		&d.ID, &d.Status, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *dealRepo) GetByID(ctx context.Context, dealID int64) (*p2pdomain.Deal, error) {
	const q = `
SELECT id, offer_id, responder_id, status, created_at, updated_at
FROM "Deal"
WHERE id = $1
`
	var d p2pdomain.Deal
	var updatedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, q, dealID).Scan(
		&d.ID, &d.OfferID, &d.ResponderID, &d.Status, &d.CreatedAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	if updatedAt.Valid {
		t := updatedAt.Time
		d.UpdatedAt = &t
	}
	return &d, nil
}

func (r *dealRepo) GetWithOffer(ctx context.Context, dealID int64) (*p2pdomain.DealWithOffer, error) {
	const q = `
SELECT
  d.id, d.offer_id, d.responder_id, d.status, d.created_at, d.updated_at,
  o.id, o.user_id, o.amount, o.currency, u.email
FROM "Deal" d
JOIN "Offer" o ON o.id = d.offer_id
JOIN "User"  u ON u.id = o.user_id
WHERE d.id = $1
`
	var (
		d         p2pdomain.Deal
		updatedAt sql.NullTime
		offerInfo p2pdomain.OfferInfo
	)
	err := r.db.QueryRowContext(ctx, q, dealID).Scan(
		&d.ID, &d.OfferID, &d.ResponderID, &d.Status, &d.CreatedAt, &updatedAt,
		&offerInfo.ID, &offerInfo.UserID, &offerInfo.Amount, &offerInfo.Currency, &offerInfo.UserEmail,
	)
	if err != nil {
		return nil, err
	}
	if updatedAt.Valid {
		t := updatedAt.Time
		d.UpdatedAt = &t
	}
	return &p2pdomain.DealWithOffer{
		Deal:  d,
		Offer: offerInfo,
	}, nil
}

func (r *dealRepo) UpdateStatus(ctx context.Context, dealID int64, status p2pdomain.DealStatus) error {
	const q = `
UPDATE "Deal"
SET status = $2, updated_at = NOW()
WHERE id = $1
`
	_, err := r.db.ExecContext(ctx, q, dealID, status)
	return err
}

func (r *dealRepo) IsOfferTaken(ctx context.Context, offerID int64) (bool, error) {
	const q = `SELECT 1 FROM "Deal" WHERE offer_id = $1 LIMIT 1`
	var x int
	err := r.db.QueryRowContext(ctx, q, offerID).Scan(&x)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (r *dealRepo) IsOfferActive(ctx context.Context, offerID int64) (bool, error) {
	const q = `SELECT status FROM "Offer" WHERE id = $1`
	var status string
	err := r.db.QueryRowContext(ctx, q, offerID).Scan(&status)
	if err != nil {
		return false, err
	}
	return status == "ACTIVE", nil
}

func (r *dealRepo) IsParticipant(ctx context.Context, dealID, userID int64) (bool, error) {
	const q = `
SELECT 1
FROM "Deal" d
JOIN "Offer" o ON o.id = d.offer_id
WHERE d.id = $1 AND (d.responder_id = $2 OR o.user_id = $2)
LIMIT 1
`
	var x int
	err := r.db.QueryRowContext(ctx, q, dealID, userID).Scan(&x)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (r *dealRepo) UnfreezeUSDTByUser(ctx context.Context, userID int64, amount float64) error {
	// 1) найти кошелёк пользователя
	const qWallet = `SELECT id FROM "Wallet" WHERE user_id = $1 ORDER BY id LIMIT 1`
	var walletID int64
	if err := r.db.QueryRowContext(ctx, qWallet, userID).Scan(&walletID); err != nil {
		return err
	}

	// 2) безопасно уменьшить frozen (только если хватает)
	const qUnfreeze = `
UPDATE "WalletBalance"
SET frozen = frozen - $2, updated_at = NOW()
WHERE wallet_id = $1 AND currency = 'USDT' AND frozen >= $2
`
	res, err := r.db.ExecContext(ctx, qUnfreeze, walletID, amount)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("not enough frozen USDT to unfreeze: user_id=%d amount=%.8f", userID, amount)
	}
	return nil
}

// (опционально) утилита — можно использовать, если нужно явное обновление updated_at на Offer
func touchOfferUpdatedAt(ctx context.Context, db *sql.DB, offerID int64) error {
	const q = `UPDATE "Offer" SET created_at = created_at WHERE id = $1`
	_, err := db.ExecContext(ctx, q, offerID)
	return err
}

// (опционально) транзакционный helper, если решишь исп. в сервисе
func withTx(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// для полноты — если где-то понадобится выборка статуса/времени быстро
func scanDealRow(row *sql.Row) (*p2pdomain.Deal, error) {
	var (
		d         p2pdomain.Deal
		updatedAt sql.NullTime
	)
	err := row.Scan(
		&d.ID, &d.OfferID, &d.ResponderID, &d.Status, &d.CreatedAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	if updatedAt.Valid {
		t := updatedAt.Time
		d.UpdatedAt = &t
	}
	return &d, nil
}

// на случай, если где-то пригодится список по офферу
func (r *dealRepo) listByOfferID(ctx context.Context, offerID int64) ([]p2pdomain.Deal, error) {
	const q = `
SELECT id, offer_id, responder_id, status, created_at, updated_at
FROM "Deal"
WHERE offer_id = $1
ORDER BY created_at DESC
`
	rows, err := r.db.QueryContext(ctx, q, offerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []p2pdomain.Deal
	for rows.Next() {
		var d p2pdomain.Deal
		var updatedAt sql.NullTime
		if err := rows.Scan(&d.ID, &d.OfferID, &d.ResponderID, &d.Status, &d.CreatedAt, &updatedAt); err != nil {
			return nil, err
		}
		if updatedAt.Valid {
			t := updatedAt.Time
			d.UpdatedAt = &t
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// удобный zero time для тестов/моков
var zeroTime = time.Time{}
