package user_profile

import (
	"context"
	"fmt"

	"github.com/tapiaw38/coren-app-be/internal/domain"
	apperrors "github.com/tapiaw38/coren-app-be/internal/platform/errors"
	"github.com/tapiaw38/coren-app-be/internal/platform/errors/mappings"
)

func (r *repository) List(ctx context.Context, filters ListFilterOptions) ([]*domain.UserProfile, apperrors.ApplicationError) {
	query := `
		SELECT id, user_id, email, first_name, last_name, is_blocked, blocked_reason,
		       credits, free_trial_ends_at, created_at, updated_at
		FROM user_profiles
		WHERE 1=1`

	args := []any{}
	idx := 1

	if filters.IsBlocked != nil {
		query += fmt.Sprintf(" AND is_blocked = $%d", idx)
		args = append(args, *filters.IsBlocked)
		idx++
	}
	if filters.Search != "" {
		query += fmt.Sprintf(" AND (email ILIKE $%d OR first_name ILIKE $%d OR last_name ILIKE $%d)", idx, idx, idx)
		args = append(args, "%"+filters.Search+"%")
		idx++
	}

	query += " ORDER BY created_at DESC"

	if filters.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", idx)
		args = append(args, filters.Limit)
		idx++
	}
	if filters.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", idx)
		args = append(args, filters.Offset)
		idx++
	}
	_ = idx

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.UserProfileListQueryError, err)
	}
	defer rows.Close()

	var profiles []*domain.UserProfile
	for rows.Next() {
		p := &domain.UserProfile{}
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.Email, &p.FirstName, &p.LastName,
			&p.IsBlocked, &p.BlockedReason, &p.Credits, &p.FreeTrialEndsAt,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, apperrors.NewApplicationError(mappings.UserProfileListQueryError, err)
		}
		profiles = append(profiles, p)
	}

	return profiles, nil
}
