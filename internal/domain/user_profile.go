package domain

import "time"

type UserProfile struct {
	ID               string
	UserID           string
	Email            string
	FirstName        string
	LastName         string
	IsBlocked        bool
	BlockedReason    *string
	Credits          int64
	FreeTrialEndsAt  *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
