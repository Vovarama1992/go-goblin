package userhttp

type WalletDTO struct {
	ID         int64    `json:"id"`
	Address    string   `json:"address"`
	Blockchain string   `json:"blockchain"`
	TRX        *float64 `json:"trx,omitempty"`  // на будущее
	USDT       *float64 `json:"usdt,omitempty"` // на будущее
}

type UserWithWalletsDTO struct {
	ID      int64       `json:"id"`
	Email   string      `json:"email"`
	Name    string      `json:"name"`
	Wallets []WalletDTO `json:"wallets"`
}
