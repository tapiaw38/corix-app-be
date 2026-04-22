package credit

import (
	"context"

	"github.com/tapiaw38/coren-app-be/internal/domain"
	apperrors "github.com/tapiaw38/coren-app-be/internal/platform/errors"
	"github.com/tapiaw38/coren-app-be/internal/platform/errors/mappings"
)

func (r *repository) Create(ctx context.Context, tx domain.CreditTransaction) (string, apperrors.ApplicationError) {
	query := `
		INSERT INTO credit_transactions (id, user_profile_id, amount, type, description, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id;`

	row := r.db.QueryRowContext(ctx, query,
		tx.ID, tx.UserProfileID, tx.Amount, tx.Type, tx.Description, tx.CreatedAt,
	)
	if row.Err() != nil {
		return "", apperrors.NewApplicationError(mappings.CreditAddQueryError, row.Err())
	}

	var id string
	if err := row.Scan(&id); err != nil {
		return "", apperrors.NewApplicationError(mappings.CreditAddQueryError, err)
	}

	return id, nil
}

func (r *repository) GetBalance(ctx context.Context, userProfileID string) (int64, apperrors.ApplicationError) {
	query := `
		SELECT COALESCE(
			SUM(CASE WHEN type = 'add' THEN amount ELSE -amount END),
			0
		)
		FROM credit_transactions
		WHERE user_profile_id = $1;`

	row := r.db.QueryRowContext(ctx, query, userProfileID)
	if row.Err() != nil {
		return 0, apperrors.NewApplicationError(mappings.CreditGetQueryError, row.Err())
	}

	var balance int64
	if err := row.Scan(&balance); err != nil {
		return 0, apperrors.NewApplicationError(mappings.CreditGetQueryError, err)
	}

	return balance, nil
}

func (r *repository) List(ctx context.Context, userProfileID string) ([]*domain.CreditTransaction, apperrors.ApplicationError) {
	query := `
		SELECT id, user_profile_id, amount, type, description, created_at
		FROM credit_transactions
		WHERE user_profile_id = $1
		ORDER BY created_at DESC;`

	rows, err := r.db.QueryContext(ctx, query, userProfileID)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.CreditGetQueryError, err)
	}
	defer rows.Close()

	var txs []*domain.CreditTransaction
	for rows.Next() {
		tx := &domain.CreditTransaction{}
		if err := rows.Scan(&tx.ID, &tx.UserProfileID, &tx.Amount, &tx.Type, &tx.Description, &tx.CreatedAt); err != nil {
			return nil, apperrors.NewApplicationError(mappings.CreditGetQueryError, err)
		}
		txs = append(txs, tx)
	}

	return txs, nil
}
