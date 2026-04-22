package mappings

import "net/http"

var (
	UserProfileGetQueryError = ErrorDetails{
		"user-profile:get:query-error",
		http.StatusInternalServerError,
		"failed to retrieve user profile",
	}

	UserProfileGetNotFoundError = ErrorDetails{
		"user-profile:get:not-found",
		http.StatusNotFound,
		"user profile not found",
	}

	UserProfileCreateQueryError = ErrorDetails{
		"user-profile:create:query-error",
		http.StatusInternalServerError,
		"failed to create user profile",
	}

	UserProfileUpdateQueryError = ErrorDetails{
		"user-profile:update:query-error",
		http.StatusInternalServerError,
		"failed to update user profile",
	}

	UserProfileListQueryError = ErrorDetails{
		"user-profile:list:query-error",
		http.StatusInternalServerError,
		"failed to list user profiles",
	}

	UserProfileBlockedError = ErrorDetails{
		"user-profile:access:blocked",
		http.StatusForbidden,
		"user account is blocked",
	}

	CreditAddQueryError = ErrorDetails{
		"credit:add:query-error",
		http.StatusInternalServerError,
		"failed to add credits",
	}

	CreditGetQueryError = ErrorDetails{
		"credit:get:query-error",
		http.StatusInternalServerError,
		"failed to retrieve credit balance",
	}

	CreditInsufficientError = ErrorDetails{
		"credit:use:insufficient",
		http.StatusPaymentRequired,
		"insufficient credits",
	}

	LicenseInactiveError = ErrorDetails{
		"license:verify:inactive",
		http.StatusForbidden,
		"no active license found",
	}
)
