package credit

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	uprof "github.com/tapiaw38/corix-app-be/internal/adapters/datasources/repositories/user_profile"
	"github.com/tapiaw38/corix-app-be/internal/domain"
	"github.com/tapiaw38/corix-app-be/internal/platform/appcontext"
	apperrors "github.com/tapiaw38/corix-app-be/internal/platform/errors"
	"github.com/tapiaw38/corix-app-be/internal/platform/errors/mappings"
)

type AddUsecase interface {
	Execute(ctx context.Context, input AddInput) (*CreditTransactionOutput, apperrors.ApplicationError)
}

type AddInput struct {
	UserID      string
	Amount      int64
	Description string
}

type addUsecase struct {
	contextFactory appcontext.Factory
}

func NewAddUsecase(contextFactory appcontext.Factory) AddUsecase {
	return &addUsecase{contextFactory: contextFactory}
}

func (u *addUsecase) Execute(ctx context.Context, input AddInput) (*CreditTransactionOutput, apperrors.ApplicationError) {
	if input.Amount <= 0 {
		return nil, apperrors.NewApplicationError(mappings.InvalidParamsError, errors.New("amount must be greater than 0"))
	}

	app := u.contextFactory()

	p, appErr := app.Repositories.UserProfile.Get(ctx, uprof.GetFilterOptions{UserID: input.UserID})
	if appErr != nil {
		return nil, appErr
	}

	tx := domain.CreditTransaction{
		ID:            uuid.New().String(),
		UserProfileID: p.ID,
		Amount:        input.Amount,
		Type:          domain.CreditTxTypeAdd,
		Description:   input.Description,
		CreatedAt:     time.Now(),
	}

	// update credits in user_profile
	p.Credits += input.Amount
	if _, appErr := app.Repositories.UserProfile.Update(ctx, p.ID, p); appErr != nil {
		return nil, appErr
	}

	id, appErr := app.Repositories.Credit.Create(ctx, tx)
	if appErr != nil {
		return nil, appErr
	}
	tx.ID = id

	return toTxOutput(&tx), nil
}
