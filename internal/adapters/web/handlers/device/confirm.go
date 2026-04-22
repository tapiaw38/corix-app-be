package device

import (
	"net/http"

	"github.com/gin-gonic/gin"
	devicestore "github.com/tapiaw38/corix-app-be/internal/platform/device"
)

func NewConfirmHandler(store *devicestore.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Code string `json:"code" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "code is required"})
			return
		}

		rawToken, _ := c.Request.Context().Value("rawToken").(string)
		if rawToken == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}

		if !store.Confirm(body.Code, rawToken) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or expired device code"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "approved"})
	}
}
