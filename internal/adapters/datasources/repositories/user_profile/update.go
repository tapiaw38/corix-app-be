package user_profile

import (
	"context"
	"time"

	"github.com/tapiaw38/coren-app-be/internal/domain"
	apperrors "github.com/tapiaw38/coren-app-be/internal/platform/errors"
	"github.com/tapiaw38/coren-app-be/internal/platform/errors/mappings"
)

func (r *repository) Update(ctx context.Context, id string, p *domain.UserProfile) (string, apperrors.ApplicationError) {
	query := `
		UPDATE user_profiles
		SET is_blocked = $1, blocked_reason = $2, credits = $3,
		    free_trial_ends_at = $4, updated_at = $5
		WHERE id = $6
		RETURNING id;`

	row := r.db.QueryRowContext(ctx, query,
		p.IsBlocked, p.BlockedReason, p.Credits,
		p.FreeTrialEndsAt, time.Now(), id,
	)
	if row.Err() != nil {
		return "", apperrors.NewApplicationError(mappings.UserProfileUpdateQueryError, row.Err())
	}

	var updatedID string
	if err := row.Scan(&updatedID); err != nil {
		return "", apperrors.NewApplicationError(mappings.UserProfileUpdateQueryError, err)
	}

	return updatedID, nil
}
