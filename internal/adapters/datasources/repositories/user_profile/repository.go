package user_profile

import (
	"context"
	"database/sql"

	"github.com/tapiaw38/corix-app-be/internal/domain"
	apperrors "github.com/tapiaw38/corix-app-be/internal/platform/errors"
)

type (
	Repository interface {
		Create(context.Context, domain.UserProfile) (string, apperrors.ApplicationError)
		Get(context.Context, GetFilterOptions) (*domain.UserProfile, apperrors.ApplicationError)
		Update(context.Context, string, *domain.UserProfile) (string, apperrors.ApplicationError)
		List(context.Context, ListFilterOptions) ([]*domain.UserProfile, apperrors.ApplicationError)
	}

	repository struct {
		db *sql.DB
	}

	GetFilterOptions struct {
		ID     string
		UserID string
	}

	ListFilterOptions struct {
		IsBlocked *bool
		Search    string
		Limit     int
		Offset    int
	}
)

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}
