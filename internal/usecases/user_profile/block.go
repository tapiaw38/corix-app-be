package user_profile

import (
	"context"

	uprof "github.com/tapiaw38/corix-app-be/internal/adapters/datasources/repositories/user_profile"
	"github.com/tapiaw38/corix-app-be/internal/platform/appcontext"
	apperrors "github.com/tapiaw38/corix-app-be/internal/platform/errors"
)

type BlockUsecase interface {
	Execute(ctx context.Context, input BlockInput) (*UserProfileOutput, apperrors.ApplicationError)
}

type BlockInput struct {
	UserID  string
	Block   bool
	Reason  *string
}

type blockUsecase struct {
	contextFactory appcontext.Factory
}

func NewBlockUsecase(contextFactory appcontext.Factory) BlockUsecase {
	return &blockUsecase{contextFactory: contextFactory}
}

func (u *blockUsecase) Execute(ctx context.Context, input BlockInput) (*UserProfileOutput, apperrors.ApplicationError) {
	app := u.contextFactory()

	p, appErr := app.Repositories.UserProfile.Get(ctx, uprof.GetFilterOptions{UserID: input.UserID})
	if appErr != nil {
		return nil, appErr
	}

	p.IsBlocked = input.Block
	if input.Block {
		p.BlockedReason = input.Reason
	} else {
		p.BlockedReason = nil
	}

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
