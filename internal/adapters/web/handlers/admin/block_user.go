package admin

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apperrors "github.com/tapiaw38/coren-app-be/internal/platform/errors"
	"github.com/tapiaw38/coren-app-be/internal/platform/errors/mappings"
	userprofile "github.com/tapiaw38/coren-app-be/internal/usecases/user_profile"
)

type blockInput struct {
	Block  bool    `json:"block"`
	Reason *string `json:"reason,omitempty"`
}

func NewBlockUserHandler(usecase userprofile.BlockUsecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("user_id")

		var input blockInput
		if err := c.ShouldBindJSON(&input); err != nil {
			appErr := apperrors.NewApplicationError(mappings.RequestBodyParsingError, err)
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		output, appErr := usecase.Execute(c.Request.Context(), userprofile.BlockInput{
			UserID: userID,
			Block:  input.Block,
			Reason: input.Reason,
		})
		if appErr != nil {
			appErr.Log(c.Request.Context())
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		c.JSON(http.StatusOK, output)
	}
}
