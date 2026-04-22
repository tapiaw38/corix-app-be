package credit

import (
	"time"

	"github.com/tapiaw38/coren-app-be/internal/domain"
)

type CreditTransactionOutput struct {
	ID            string    `json:"id"`
	UserProfileID string    `json:"user_profile_id"`
	Amount        int64     `json:"amount"`
	Type          string    `json:"type"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}

type BalanceOutput struct {
	Balance      int64                      `json:"balance"`
	Transactions []*CreditTransactionOutput `json:"transactions"`
}

func toTxOutput(tx *domain.CreditTransaction) *CreditTransactionOutput {
	return &CreditTransactionOutput{
		ID:            tx.ID,
		UserProfileID: tx.UserProfileID,
		Amount:        tx.Amount,
		Type:          string(tx.Type),
		Description:   tx.Description,
		CreatedAt:     tx.CreatedAt,
	}
}
