package admin

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apperrors "github.com/tapiaw38/corix-app-be/internal/platform/errors"
	"github.com/tapiaw38/corix-app-be/internal/platform/errors/mappings"
	"github.com/tapiaw38/corix-app-be/internal/usecases/credit"
)

type addCreditsInput struct {
	Amount      int64  `json:"amount" binding:"required,min=1"`
	Description string `json:"description"`
}

func NewAddCreditsHandler(usecase credit.AddUsecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("user_id")

		var input addCreditsInput
		if err := c.ShouldBindJSON(&input); err != nil {
			appErr := apperrors.NewApplicationError(mappings.RequestBodyParsingError, err)
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		output, appErr := usecase.Execute(c.Request.Context(), credit.AddInput{
			UserID:      userID,
			Amount:      input.Amount,
			Description: input.Description,
		})
		if appErr != nil {
			appErr.Log(c.Request.Context())
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		c.JSON(http.StatusCreated, output)
	}
}
