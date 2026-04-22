package credit

import (
	"context"

	uprof "github.com/tapiaw38/coren-app-be/internal/adapters/datasources/repositories/user_profile"
	"github.com/tapiaw38/coren-app-be/internal/platform/appcontext"
	apperrors "github.com/tapiaw38/coren-app-be/internal/platform/errors"
)

type GetBalanceUsecase interface {
	Execute(ctx context.Context, userID string) (*BalanceOutput, apperrors.ApplicationError)
}

type getBalanceUsecase struct {
	contextFactory appcontext.Factory
}

func NewGetBalanceUsecase(contextFactory appcontext.Factory) GetBalanceUsecase {
	return &getBalanceUsecase{contextFactory: contextFactory}
}

func (u *getBalanceUsecase) Execute(ctx context.Context, userID string) (*BalanceOutput, apperrors.ApplicationError) {
	app := u.contextFactory()

	p, appErr := app.Repositories.UserProfile.Get(ctx, uprof.GetFilterOptions{UserID: userID})
	if appErr != nil {
		return nil, appErr
	}

	txs, appErr := app.Repositories.Credit.List(ctx, p.ID)
	if appErr != nil {
		return nil, appErr
	}

	out := make([]*CreditTransactionOutput, len(txs))
	for i, tx := range txs {
		out[i] = toTxOutput(tx)
	}

	return &BalanceOutput{Balance: p.Credits, Transactions: out}, nil
}
