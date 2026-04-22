package usecases

import (
	"github.com/tapiaw38/coren-app-be/internal/platform/appcontext"
	"github.com/tapiaw38/coren-app-be/internal/usecases/credit"
	"github.com/tapiaw38/coren-app-be/internal/usecases/license"
	userprofile "github.com/tapiaw38/coren-app-be/internal/usecases/user_profile"
)

type Usecases struct {
	UserProfile UserProfile
	Credit      Credit
	License     License
}

type UserProfile struct {
	CreateOrGetUsecase     userprofile.CreateOrGetUsecase
	GetUsecase             userprofile.GetUsecase
	ListUsecase            userprofile.ListUsecase
	BlockUsecase           userprofile.BlockUsecase
	ExtendFreeTrialUsecase userprofile.ExtendFreeTrialUsecase
}

type Credit struct {
	AddUsecase        credit.AddUsecase
	GetBalanceUsecase credit.GetBalanceUsecase
}

type License struct {
	VerifyUsecase license.VerifyUsecase
}

func CreateUsecases(contextFactory appcontext.Factory) *Usecases {
	return &Usecases{
		UserProfile: UserProfile{
			CreateOrGetUsecase:     userprofile.NewCreateOrGetUsecase(contextFactory),
			GetUsecase:             userprofile.NewGetUsecase(contextFactory),
			ListUsecase:            userprofile.NewListUsecase(contextFactory),
			BlockUsecase:           userprofile.NewBlockUsecase(contextFactory),
			ExtendFreeTrialUsecase: userprofile.NewExtendFreeTrialUsecase(contextFactory),
		},
		Credit: Credit{
			AddUsecase:        credit.NewAddUsecase(contextFactory),
			GetBalanceUsecase: credit.NewGetBalanceUsecase(contextFactory),
		},
		License: License{
			VerifyUsecase: license.NewVerifyUsecase(contextFactory),
		},
	}
}
