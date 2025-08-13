package infra

import (
	"context"
	"database/sql"

	"github.com/Vovarama1992/go-goblin/internal/user/models"
	"github.com/Vovarama1992/go-goblin/internal/user/ports"
	walletModels "github.com/Vovarama1992/go-goblin/internal/wallet/models"
	"github.com/sony/gobreaker"
)

type Repo struct {
	db      *sql.DB
	breaker *gobreaker.CircuitBreaker
}

func NewRepo(db *sql.DB, br *gobreaker.CircuitBreaker) *Repo {
	return &Repo{db: db, breaker: br}
}

func (r *Repo) GetByID(ctx context.Context, id int64) (*models.User, error) {
	var u models.User
	_, err := r.breaker.Execute(func() (any, error) {
		return nil, r.db.QueryRowContext(ctx,
			`SELECT id, email, name, created_at, updated_at
			 FROM "User" WHERE id=$1`,
			id,
		).Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt, &u.UpdatedAt)
	})
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &u, err
}

func (r *Repo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	_, err := r.breaker.Execute(func() (any, error) {
		return nil, r.db.QueryRowContext(ctx,
			`SELECT id, email, name, created_at, updated_at
			 FROM "User" WHERE email=$1`,
			email,
		).Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt, &u.UpdatedAt)
	})
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &u, err
}

func (r *Repo) GetUserWithWallets(ctx context.Context, id int64) (*models.User, []walletModels.Wallet, error) {
	rowsAny, err := r.breaker.Execute(func() (any, error) {
		return r.db.QueryContext(ctx,
			`SELECT u.id, u.email, u.name, u.created_at, u.updated_at,
			        w.id, w.user_id, w.address, w.private_key, w.blockchain, w.created_at, w.updated_at
			 FROM "User" u
			 LEFT JOIN "Wallet" w ON w.user_id = u.id
			 WHERE u.id = $1`,
			id,
		)
	})
	if err != nil {
		return nil, nil, err
	}
	rows := rowsAny.(*sql.Rows)
	defer rows.Close()

	var (
		user    models.User
		wallets []walletModels.Wallet
		first   = true
	)
	for rows.Next() {
		var w walletModels.Wallet
		if first {
			if err := rows.Scan(
				&user.ID, &user.Email, &user.Name, &user.CreatedAt, &user.UpdatedAt,
				&w.ID, &w.UserID, &w.Address, &w.EncryptedPrivateKey, &w.Blockchain, &w.CreatedAt, &w.UpdatedAt,
			); err != nil {
				return nil, nil, err
			}
			first = false
		} else {
			if err := rows.Scan(
				new(any), new(any), new(any), new(any), new(any),
				&w.ID, &w.UserID, &w.Address, &w.EncryptedPrivateKey, &w.Blockchain, &w.CreatedAt, &w.UpdatedAt,
			); err != nil {
				return nil, nil, err
			}
		}
		if w.ID != 0 {
			wallets = append(wallets, w)
		}
	}
	if first {
		return nil, nil, nil
	}
	return &user, wallets, nil
}

func (r *Repo) Create(ctx context.Context, email, hashedPassword, name string) (int64, error) {
	var id int64
	_, err := r.breaker.Execute(func() (any, error) {
		return nil, r.db.QueryRowContext(ctx,
			`INSERT INTO "User"(email, password, name, created_at)
			 VALUES ($1,$2,$3,NOW())
			 RETURNING id`,
			email, hashedPassword, name,
		).Scan(&id)
	})
	return id, err
}

var _ ports.UserRepo = (*Repo)(nil)
