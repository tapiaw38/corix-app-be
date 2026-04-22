package admin

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	userprofile "github.com/tapiaw38/coren-app-be/internal/usecases/user_profile"
)

func NewListUsersHandler(usecase userprofile.ListUsecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input userprofile.ListInput

		if v := c.Query("is_blocked"); v != "" {
			b := v == "true"
			input.IsBlocked = &b
		}
		input.Search = c.Query("search")
		input.Limit, _ = strconv.Atoi(c.DefaultQuery("limit", "50"))
		input.Offset, _ = strconv.Atoi(c.DefaultQuery("offset", "0"))

		output, appErr := usecase.Execute(c.Request.Context(), input)
		if appErr != nil {
			appErr.Log(c.Request.Context())
			c.JSON(appErr.StatusCode(), appErr)
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": output})
	}
}
