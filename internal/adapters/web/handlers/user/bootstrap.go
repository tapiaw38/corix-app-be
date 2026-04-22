package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apperrors "github.com/tapiaw38/coren-app-be/internal/platform/errors"
	"github.com/tapiaw38/coren-app-be/internal/platform/errors/mappings"
	userprofile "github.com/tapiaw38/coren-app-be/internal/usecases/user_profile"
)

type bootstrapInput struct {
	Email     string `json:"email" binding:"required,email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func NewBootstrapHandler(usecase userprofile.CreateOrGetUsecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Request.Context().Value("userID").(string)
		if userID == "" {
			appErr := apperrors.NewApplicationError(mappings.UnauthorizedError, nil)
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		var input bootstrapInput
		if err := c.ShouldBindJSON(&input); err != nil {
			appErr := apperrors.NewApplicationError(mappings.RequestBodyParsingError, err)
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		output, appErr := usecase.Execute(c.Request.Context(), userprofile.CreateOrGetInput{
			UserID:    userID,
			Email:     input.Email,
			FirstName: input.FirstName,
			LastName:  input.LastName,
		})
		if appErr != nil {
			appErr.Log(c.Request.Context())
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		c.JSON(http.StatusOK, output)
	}
}
