package device

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	devicestore "github.com/tapiaw38/corix-app-be/internal/platform/device"
)

const deviceCodeTTL = 5 * time.Minute

func NewRequestHandler(store *devicestore.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate device code"})
			return
		}
		code := hex.EncodeToString(b)
		store.Create(code, deviceCodeTTL)
		c.JSON(http.StatusOK, gin.H{
			"device_code": code,
			"expires_in":  int(deviceCodeTTL.Seconds()),
		})
	}
}
