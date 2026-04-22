package domain

import "time"

type CreditTxType string

const (
	CreditTxTypeAdd  CreditTxType = "add"
	CreditTxTypeUse  CreditTxType = "use"
)

type CreditTransaction struct {
	ID            string
	UserProfileID string
	Amount        int64
	Type          CreditTxType
	Description   string
	CreatedAt     time.Time
}
