package txhttp

import (
	"time"

	txmodels "github.com/Vovarama1992/go-goblin/internal/transaction/models"
)

type InternalTransferRequestDTO struct {
	RecipientEmail string  `json:"recipient_email"`
	Amount         float64 `json:"amount"`
}

type ExternalTransferRequestDTO struct {
	ExternalAddress string  `json:"external_address"`
	Amount          float64 `json:"amount"`
}

// Ответ одной транзакции для списка
type TransactionDTO struct {
	ID              int64      `json:"id"`
	TxHash          *string    `json:"tx_hash,omitempty"`
	Type            string     `json:"type"`
	Status          string     `json:"status"`
	Amount          float64    `json:"amount"`
	Currency        string     `json:"currency"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty"`
	Direction       *string    `json:"direction,omitempty"` // "IN" | "OUT"
	SenderEmail     *string    `json:"sender_email,omitempty"`
	RecipientEmail  *string    `json:"recipient_email,omitempty"`
	ExternalAddress *string    `json:"external_address,omitempty"`
}

func toTransactionDTO(m txmodels.UserTransaction) TransactionDTO {
	var dir *string
	if m.Direction != nil {
		d := string(*m.Direction)
		dir = &d
	}
	return TransactionDTO{
		ID:              m.ID,
		TxHash:          m.TxHash,
		Type:            m.Type,
		Status:          m.Status,
		Amount:          m.Amount,
		Currency:        m.Currency,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
		Direction:       dir,
		SenderEmail:     m.SenderEmail,
		RecipientEmail:  m.RecipientEmail,
		ExternalAddress: m.ExternalAddress,
	}
}
