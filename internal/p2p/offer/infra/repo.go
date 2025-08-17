package infra

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Vovarama1992/go-goblin/internal/p2p/domain"
	"github.com/Vovarama1992/go-goblin/internal/p2p/ports"
)

type offerRepo struct {
	db *sql.DB
}

func NewOfferRepo(db *sql.DB) ports.OfferRepo {
	return &offerRepo{db: db}
}

func (r *offerRepo) Create(ctx context.Context, o *domain.Offer, paymentMethodIDs []int64) (*domain.Offer, error) {
	const qOffer = `
INSERT INTO "Offer" (user_id, type, amount, price, currency, status, created_at)
VALUES ($1, $2, $3, $4, $5, $6, NOW())
RETURNING id, created_at
`
	err := r.db.QueryRowContext(ctx, qOffer,
		o.UserID, o.Type, o.Amount, o.Price, o.Currency, o.Status,
	).Scan(&o.ID, &o.CreatedAt)
	if err != nil {
		return nil, err
	}

	// связка с методами оплаты
	const qPay = `
INSERT INTO "OfferPayment" (offer_id, payment_method_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING
`
	for _, pmID := range paymentMethodIDs {
		if _, err := r.db.ExecContext(ctx, qPay, o.ID, pmID); err != nil {
			return nil, err
		}
	}
	return o, nil
}

func (r *offerRepo) GetByID(ctx context.Context, id int64) (*domain.Offer, error) {
	const q = `
SELECT id, user_id, type, amount, price, currency, status, created_at
FROM "Offer"
WHERE id = $1
`
	var o domain.Offer
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&o.ID, &o.UserID, &o.Type, &o.Amount, &o.Price, &o.Currency, &o.Status, &o.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	o.PaymentMethods, err = r.loadPaymentMethods(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *offerRepo) GetAll(ctx context.Context) ([]domain.Offer, error) {
	const q = `
SELECT id, user_id, type, amount, price, currency, status, created_at
FROM "Offer"
WHERE status = 'ACTIVE'
ORDER BY created_at DESC
`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Offer
	for rows.Next() {
		var o domain.Offer
		if err := rows.Scan(&o.ID, &o.UserID, &o.Type, &o.Amount, &o.Price, &o.Currency, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		o.PaymentMethods, _ = r.loadPaymentMethods(ctx, o.ID)
		out = append(out, o)
	}
	return out, rows.Err()
}

func (r *offerRepo) ListAvailable(ctx context.Context, f domain.OfferFilter) ([]domain.Offer, error) {
	q := `
SELECT id, user_id, type, amount, price, currency, status, created_at
FROM "Offer"
WHERE status = 'ACTIVE'
`
	args := []interface{}{}
	idx := 1

	if f.Type != "" {
		q += " AND type = $" + itoa(idx)
		args = append(args, f.Type)
		idx++
	}
	if f.Currency != "" {
		q += " AND currency = $" + itoa(idx)
		args = append(args, f.Currency)
		idx++
	}
	if f.MinAmount > 0 {
		q += " AND amount >= $" + itoa(idx)
		args = append(args, f.MinAmount)
		idx++
	}
	if f.MaxAmount > 0 {
		q += " AND amount <= $" + itoa(idx)
		args = append(args, f.MaxAmount)
		idx++
	}

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Offer
	for rows.Next() {
		var o domain.Offer
		if err := rows.Scan(&o.ID, &o.UserID, &o.Type, &o.Amount, &o.Price, &o.Currency, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		o.PaymentMethods, _ = r.loadPaymentMethods(ctx, o.ID)
		// фильтр по paymentMethodID
		if f.PaymentMethodID != 0 {
			match := false
			for _, pm := range o.PaymentMethods {
				if pm.ID == f.PaymentMethodID {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (r *offerRepo) ListByUser(ctx context.Context, userID int64) ([]domain.Offer, error) {
	const q = `
SELECT id, user_id, type, amount, price, currency, status, created_at
FROM "Offer"
WHERE user_id = $1
ORDER BY created_at DESC
`
	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Offer
	for rows.Next() {
		var o domain.Offer
		if err := rows.Scan(&o.ID, &o.UserID, &o.Type, &o.Amount, &o.Price, &o.Currency, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		o.PaymentMethods, _ = r.loadPaymentMethods(ctx, o.ID)
		out = append(out, o)
	}
	return out, rows.Err()
}

func (r *offerRepo) Cancel(ctx context.Context, id int64) error {
	const q = `UPDATE "Offer" SET status = 'CANCELLED' WHERE id = $1`
	_, err := r.db.ExecContext(ctx, q, id)
	return err
}

func (r *offerRepo) HasDeal(ctx context.Context, offerID int64) (bool, error) {
	const q = `SELECT 1 FROM "Deal" WHERE offer_id = $1 LIMIT 1`
	var dummy int
	err := r.db.QueryRowContext(ctx, q, offerID).Scan(&dummy)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (r *offerRepo) FreezeUSDT(ctx context.Context, walletID int64, amount float64) error {
	const q = `
UPDATE "WalletBalance"
SET frozen = frozen + $2
WHERE wallet_id = $1 AND currency = 'USDT'
`
	_, err := r.db.ExecContext(ctx, q, walletID, amount)
	return err
}

func (r *offerRepo) loadPaymentMethods(ctx context.Context, offerID int64) ([]domain.PaymentMethod, error) {
	const q = `
SELECT pm.id, pm.name
FROM "OfferPayment" op
JOIN "PaymentMethod" pm ON pm.id = op.payment_method_id
WHERE op.offer_id = $1
`
	rows, err := r.db.QueryContext(ctx, q, offerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.PaymentMethod
	for rows.Next() {
		var pm domain.PaymentMethod
		if err := rows.Scan(&pm.ID, &pm.Name); err != nil {
			return nil, err
		}
		out = append(out, pm)
	}
	return out, rows.Err()
}

// helper для ListAvailable
func itoa(i int) string { return fmt.Sprintf("%d", i) }
