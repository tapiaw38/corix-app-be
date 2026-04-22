package user_profile

import (
	"context"

	uprof "github.com/tapiaw38/coren-app-be/internal/adapters/datasources/repositories/user_profile"
	"github.com/tapiaw38/coren-app-be/internal/platform/appcontext"
	apperrors "github.com/tapiaw38/coren-app-be/internal/platform/errors"
)

type ListUsecase interface {
	Execute(ctx context.Context, input ListInput) ([]*UserProfileOutput, apperrors.ApplicationError)
}

type ListInput struct {
	IsBlocked *bool
	Search    string
	Limit     int
	Offset    int
}

type listUsecase struct {
	contextFactory appcontext.Factory
}

func NewListUsecase(contextFactory appcontext.Factory) ListUsecase {
	return &listUsecase{contextFactory: contextFactory}
}

func (u *listUsecase) Execute(ctx context.Context, input ListInput) ([]*UserProfileOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	profiles, appErr := app.Repositories.UserProfile.List(ctx, uprof.ListFilterOptions{
		IsBlocked: input.IsBlocked,
		Search:    input.Search,
		Limit:     input.Limit,
		Offset:    input.Offset,
	})
	if appErr != nil {
		return nil, appErr
	}

	out := make([]*UserProfileOutput, len(profiles))
	for i, p := range profiles {
		out[i] = toOutput(p)
	}
	return out, nil
}
