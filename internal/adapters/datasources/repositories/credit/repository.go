package credit

import (
	"context"
	"database/sql"

	"github.com/tapiaw38/corix-app-be/internal/domain"
	apperrors "github.com/tapiaw38/corix-app-be/internal/platform/errors"
)

type (
	Repository interface {
		Create(context.Context, domain.CreditTransaction) (string, apperrors.ApplicationError)
		GetBalance(context.Context, string) (int64, apperrors.ApplicationError)
		List(context.Context, string) ([]*domain.CreditTransaction, apperrors.ApplicationError)
	}

	repository struct {
		db *sql.DB
	}
)

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}
