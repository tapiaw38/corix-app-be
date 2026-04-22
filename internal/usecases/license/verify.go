package license

import (
	"context"
	"time"

	uprof "github.com/tapiaw38/corix-app-be/internal/adapters/datasources/repositories/user_profile"
	"github.com/tapiaw38/corix-app-be/internal/platform/appcontext"
	apperrors "github.com/tapiaw38/corix-app-be/internal/platform/errors"
	"github.com/tapiaw38/corix-app-be/internal/platform/errors/mappings"
)

type VerifyUsecase interface {
	Execute(ctx context.Context, userID string, token string) (*LicenseOutput, apperrors.ApplicationError)
}

// LicenseOutput is the JSON response for GET /users/me/license.
// Business rules (beta product, no payments):
//   - plan: always "beta"
//   - status: "beta" while in free trial, "expired" after
//   - has_subscription: always false
//   - grace_active: always false (corix-proxi handles grace)
//   - credits: always 0
//   - is_active: true during free trial, false when expired
//   - is_in_free_trial: true while free_trial_ends_at > now()
//   - access_expires_at == free_trial_ends_at
type LicenseOutput struct {
	IsActive        bool   `json:"is_active"`
	HasSubscription bool   `json:"has_subscription"`
	IsInFreeTrial   bool   `json:"is_in_free_trial"`
	FreeTrialEndsAt string `json:"free_trial_ends_at"`
	AccessExpiresAt string `json:"access_expires_at"`
	GraceActive     bool   `json:"grace_active"`
	Plan            string `json:"plan"`
	Status          string `json:"status"`
	Credits         int64  `json:"credits"`
}

type verifyUsecase struct {
	contextFactory appcontext.Factory
}

func NewVerifyUsecase(contextFactory appcontext.Factory) VerifyUsecase {
	return &verifyUsecase{contextFactory: contextFactory}
}

func (u *verifyUsecase) Execute(ctx context.Context, userID string, _ string) (*LicenseOutput, apperrors.ApplicationError) {
	app := u.contextFactory()

	p, appErr := app.Repositories.UserProfile.Get(ctx, uprof.GetFilterOptions{UserID: userID})
	if appErr != nil {
		return nil, appErr
	}

	if p.IsBlocked {
		return nil, apperrors.NewApplicationError(mappings.UserProfileBlockedError, nil)
	}

	out := &LicenseOutput{
		HasSubscription: false,
		GraceActive:     false,
		Plan:            "beta",
		Status:          "expired",
		Credits:         0,
	}

	if p.FreeTrialEndsAt != nil {
		formatted := p.FreeTrialEndsAt.UTC().Truncate(time.Second).Format(time.RFC3339)
		out.FreeTrialEndsAt = formatted
		out.AccessExpiresAt = formatted

		if time.Now().Before(*p.FreeTrialEndsAt) {
			out.IsInFreeTrial = true
			out.IsActive = true
			out.Status = "beta"
		}
	}

	return out, nil
}
