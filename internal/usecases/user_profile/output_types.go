package user_profile

import (
	"time"

	"github.com/tapiaw38/coren-app-be/internal/domain"
)

type UserProfileOutput struct {
	ID              string     `json:"id"`
	UserID          string     `json:"user_id"`
	Email           string     `json:"email"`
	FirstName       string     `json:"first_name"`
	LastName        string     `json:"last_name"`
	IsBlocked       bool       `json:"is_blocked"`
	BlockedReason   *string    `json:"blocked_reason,omitempty"`
	Credits         int64      `json:"credits"`
	FreeTrialEndsAt *time.Time `json:"free_trial_ends_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func toOutput(p *domain.UserProfile) *UserProfileOutput {
	return &UserProfileOutput{
		ID:              p.ID,
		UserID:          p.UserID,
		Email:           p.Email,
		FirstName:       p.FirstName,
		LastName:        p.LastName,
		IsBlocked:       p.IsBlocked,
		BlockedReason:   p.BlockedReason,
		Credits:         p.Credits,
		FreeTrialEndsAt: p.FreeTrialEndsAt,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}
}
