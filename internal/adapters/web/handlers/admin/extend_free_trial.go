package admin

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apperrors "github.com/tapiaw38/coren-app-be/internal/platform/errors"
	"github.com/tapiaw38/coren-app-be/internal/platform/errors/mappings"
	userprofile "github.com/tapiaw38/coren-app-be/internal/usecases/user_profile"
)

type extendFreeTrialInput struct {
	Days int `json:"days" binding:"required,min=1"`
}

func NewExtendFreeTrialHandler(usecase userprofile.ExtendFreeTrialUsecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("user_id")

		var input extendFreeTrialInput
		if err := c.ShouldBindJSON(&input); err != nil {
			appErr := apperrors.NewApplicationError(mappings.RequestBodyParsingError, err)
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		output, appErr := usecase.Execute(c.Request.Context(), userprofile.ExtendFreeTrialInput{
			UserID: userID,
			Days:   input.Days,
		})
		if appErr != nil {
			appErr.Log(c.Request.Context())
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		c.JSON(http.StatusOK, output)
	}
}
