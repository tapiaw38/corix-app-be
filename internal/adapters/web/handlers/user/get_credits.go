package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apperrors "github.com/tapiaw38/coren-app-be/internal/platform/errors"
	"github.com/tapiaw38/coren-app-be/internal/platform/errors/mappings"
	"github.com/tapiaw38/coren-app-be/internal/usecases/credit"
)

func NewGetCreditsHandler(usecase credit.GetBalanceUsecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Request.Context().Value("userID").(string)
		if userID == "" {
			appErr := apperrors.NewApplicationError(mappings.UnauthorizedError, nil)
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		output, appErr := usecase.Execute(c.Request.Context(), userID)
		if appErr != nil {
			appErr.Log(c.Request.Context())
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		c.JSON(http.StatusOK, output)
	}
}
