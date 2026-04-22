package user_profile

import (
	"context"
	"time"

	"github.com/google/uuid"
	uprof "github.com/tapiaw38/corix-app-be/internal/adapters/datasources/repositories/user_profile"
	"github.com/tapiaw38/corix-app-be/internal/domain"
	"github.com/tapiaw38/corix-app-be/internal/platform/appcontext"
	apperrors "github.com/tapiaw38/corix-app-be/internal/platform/errors"
	"github.com/tapiaw38/corix-app-be/internal/platform/errors/mappings"
)

type CreateOrGetUsecase interface {
	Execute(ctx context.Context, input CreateOrGetInput) (*UserProfileOutput, apperrors.ApplicationError)
}

type CreateOrGetInput struct {
	UserID    string
	Email     string
	FirstName string
	LastName  string
}

type createOrGetUsecase struct {
	contextFactory appcontext.Factory
}

func NewCreateOrGetUsecase(contextFactory appcontext.Factory) CreateOrGetUsecase {
	return &createOrGetUsecase{contextFactory: contextFactory}
}

func (u *createOrGetUsecase) Execute(ctx context.Context, input CreateOrGetInput) (*UserProfileOutput, apperrors.ApplicationError) {
	app := u.contextFactory()

	existing, appErr := app.Repositories.UserProfile.Get(ctx, uprof.GetFilterOptions{UserID: input.UserID})
	if existing != nil {
		return toOutput(existing), nil
	}
	if appErr != nil && !appErr.IsBasedOn(mappings.UserProfileGetNotFoundError) {
		return nil, appErr
	}

	freeTrialEnd := time.Now().Add(30 * 24 * time.Hour)
	now := time.Now()

	p := domain.UserProfile{
		ID:              uuid.New().String(),
		UserID:          input.UserID,
		Email:           input.Email,
		FirstName:       input.FirstName,
		LastName:        input.LastName,
		IsBlocked:       false,
		Credits:         0,
		FreeTrialEndsAt: &freeTrialEnd,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	id, createErr := app.Repositories.UserProfile.Create(ctx, p)
	if createErr != nil {
		return nil, createErr
	}

	created, getErr := app.Repositories.UserProfile.Get(ctx, uprof.GetFilterOptions{ID: id})
	if getErr != nil {
		return nil, getErr
	}

	return toOutput(created), nil
}
