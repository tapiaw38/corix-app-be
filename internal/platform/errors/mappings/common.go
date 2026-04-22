package mappings

import "net/http"

var (
	RequestBodyParsingError = ErrorDetails{
		"common:request-body-parsing-error",
		http.StatusBadRequest,
		"invalid request body format",
	}

	InvalidParamsError = ErrorDetails{
		"common:invalid-params",
		http.StatusBadRequest,
		"invalid request parameters",
	}

	UnauthorizedError = ErrorDetails{
		"common:unauthorized",
		http.StatusUnauthorized,
		"unauthorized",
	}

	ForbiddenError = ErrorDetails{
		"common:forbidden",
		http.StatusForbidden,
		"forbidden",
	}

	NotFoundError = ErrorDetails{
		"common:not-found",
		http.StatusNotFound,
		"resource not found",
	}

	ConflictError = ErrorDetails{
		"common:conflict",
		http.StatusConflict,
		"resource conflict",
	}

	DatabaseQueryError = ErrorDetails{
		"common:database-query-error",
		http.StatusInternalServerError,
		"database query error",
	}

	InternalServerError = ErrorDetails{
		"common:internal-server-error",
		http.StatusInternalServerError,
		"an internal server error occurred",
	}

	ExternalServiceError = ErrorDetails{
		"common:external-service-error",
		http.StatusInternalServerError,
		"external service unavailable",
	}
)
