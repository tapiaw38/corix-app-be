package user_profile

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/tapiaw38/corix-app-be/internal/domain"
	apperrors "github.com/tapiaw38/corix-app-be/internal/platform/errors"
	"github.com/tapiaw38/corix-app-be/internal/platform/errors/mappings"
)

func (r *repository) Get(ctx context.Context, filters GetFilterOptions) (*domain.UserProfile, apperrors.ApplicationError) {
	query := `
		SELECT id, user_id, email, first_name, last_name, is_blocked, blocked_reason,
		       credits, free_trial_ends_at, created_at, updated_at
		FROM user_profiles
		WHERE 1=1`

	args := []any{}
	idx := 1

	if filters.ID != "" {
		query += fmt.Sprintf(" AND id = $%d", idx)
		args = append(args, filters.ID)
		idx++
	}
	if filters.UserID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", idx)
		args = append(args, filters.UserID)
		idx++
	}
	_ = idx

	row := r.db.QueryRowContext(ctx, query, args...)
	if row.Err() != nil {
		return nil, apperrors.NewApplicationError(mappings.UserProfileGetQueryError, row.Err())
	}

	p := &domain.UserProfile{}
	err := row.Scan(
		&p.ID, &p.UserID, &p.Email, &p.FirstName, &p.LastName,
		&p.IsBlocked, &p.BlockedReason, &p.Credits, &p.FreeTrialEndsAt,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.NewApplicationError(mappings.UserProfileGetNotFoundError, err)
		}
		return nil, apperrors.NewApplicationError(mappings.UserProfileGetQueryError, err)
	}

	return p, nil
}
