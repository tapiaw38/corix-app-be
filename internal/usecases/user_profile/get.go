package user_profile

import (
	"context"

	uprof "github.com/tapiaw38/coren-app-be/internal/adapters/datasources/repositories/user_profile"
	"github.com/tapiaw38/coren-app-be/internal/platform/appcontext"
	apperrors "github.com/tapiaw38/coren-app-be/internal/platform/errors"
)

type GetUsecase interface {
	Execute(ctx context.Context, userID string) (*UserProfileOutput, apperrors.ApplicationError)
}

type getUsecase struct {
	contextFactory appcontext.Factory
}

func NewGetUsecase(contextFactory appcontext.Factory) GetUsecase {
	return &getUsecase{contextFactory: contextFactory}
}

func (u *getUsecase) Execute(ctx context.Context, userID string) (*UserProfileOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	p, appErr := app.Repositories.UserProfile.Get(ctx, uprof.GetFilterOptions{UserID: userID})
	if appErr != nil {
		return nil, appErr
	}
	return toOutput(p), nil
}
