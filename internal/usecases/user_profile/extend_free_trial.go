package user_profile

import (
	"context"
	"time"

	uprof "github.com/tapiaw38/corix-app-be/internal/adapters/datasources/repositories/user_profile"
	"github.com/tapiaw38/corix-app-be/internal/platform/appcontext"
	apperrors "github.com/tapiaw38/corix-app-be/internal/platform/errors"
)

type ExtendFreeTrialUsecase interface {
	Execute(ctx context.Context, input ExtendFreeTrialInput) (*UserProfileOutput, apperrors.ApplicationError)
}

type ExtendFreeTrialInput struct {
	UserID string
	Days   int
}

type extendFreeTrialUsecase struct {
	contextFactory appcontext.Factory
}

func NewExtendFreeTrialUsecase(contextFactory appcontext.Factory) ExtendFreeTrialUsecase {
	return &extendFreeTrialUsecase{contextFactory: contextFactory}
}

func (u *extendFreeTrialUsecase) Execute(ctx context.Context, input ExtendFreeTrialInput) (*UserProfileOutput, apperrors.ApplicationError) {
	app := u.contextFactory()

	p, appErr := app.Repositories.UserProfile.Get(ctx, uprof.GetFilterOptions{UserID: input.UserID})
	if appErr != nil {
		return nil, appErr
	}

	base := time.Now()
	if p.FreeTrialEndsAt != nil && p.FreeTrialEndsAt.After(base) {
		base = *p.FreeTrialEndsAt
	}
	newEnd := base.Add(time.Duration(input.Days) * 24 * time.Hour)
	p.FreeTrialEndsAt = &newEnd

	_, appErr = app.Repositories.UserProfile.Update(ctx, p.ID, p)
	if appErr != nil {
		return nil, appErr
	}

	updated, appErr := app.Repositories.UserProfile.Get(ctx, uprof.GetFilterOptions{ID: p.ID})
	if appErr != nil {
		return nil, appErr
	}

	return toOutput(updated), nil
}
