package admin

import (
	"net/http"

	"github.com/gin-gonic/gin"
	userprofile "github.com/tapiaw38/corix-app-be/internal/usecases/user_profile"
)

func NewGetUserHandler(usecase userprofile.GetUsecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("user_id")

		output, appErr := usecase.Execute(c.Request.Context(), userID)
		if appErr != nil {
			appErr.Log(c.Request.Context())
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		c.JSON(http.StatusOK, output)
	}
}
