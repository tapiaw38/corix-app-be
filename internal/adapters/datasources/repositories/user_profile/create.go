package user_profile

import (
	"context"

	"github.com/tapiaw38/coren-app-be/internal/domain"
	apperrors "github.com/tapiaw38/coren-app-be/internal/platform/errors"
	"github.com/tapiaw38/coren-app-be/internal/platform/errors/mappings"
)

func (r *repository) Create(ctx context.Context, p domain.UserProfile) (string, apperrors.ApplicationError) {
	query := `
		INSERT INTO user_profiles
			(id, user_id, email, first_name, last_name, is_blocked, credits, free_trial_ends_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id;`

	row := r.db.QueryRowContext(ctx, query,
		p.ID, p.UserID, p.Email, p.FirstName, p.LastName,
		p.IsBlocked, p.Credits, p.FreeTrialEndsAt, p.CreatedAt, p.UpdatedAt,
	)
	if row.Err() != nil {
		return "", apperrors.NewApplicationError(mappings.UserProfileCreateQueryError, row.Err())
	}

	var id string
	if err := row.Scan(&id); err != nil {
		return "", apperrors.NewApplicationError(mappings.UserProfileCreateQueryError, err)
	}

	return id, nil
}
