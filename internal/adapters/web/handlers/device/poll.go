package device

import (
	"net/http"

	"github.com/gin-gonic/gin"
	devicestore "github.com/tapiaw38/coren-app-be/internal/platform/device"
)

func NewPollHandler(store *devicestore.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Query("code")
		if code == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "code is required"})
			return
		}

		entry := store.Poll(code)
		if entry == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "device code not found"})
			return
		}

		resp := gin.H{"status": string(entry.Status)}
		if entry.Status == devicestore.StatusApproved {
			resp["token"] = entry.Token
		}
		c.JSON(http.StatusOK, resp)
	}
}
