package middlewares

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tapiaw38/corix-app-be/internal/platform/config"
)

type meUserResponse struct {
	Data struct {
		Roles []struct {
			Name string `json:"name"`
		} `json:"roles"`
	} `json:"data"`
}

// RequireAdmin fetches the user's roles from auth-api-be and checks for admin/superadmin.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		rawToken, _ := c.Request.Context().Value("rawToken").(string)
		if rawToken == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		authURL := strings.TrimRight(config.GetConfigService().ServicesConfig.AuthAPIURL, "/") + "/user/me"
		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, authURL, nil)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to build request"})
			return
		}
		req.Header.Set("Authorization", "Bearer "+rawToken)

		resp, err := http.DefaultClient.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			if resp != nil {
				resp.Body.Close()
			}
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		var me meUserResponse
		if err := json.Unmarshal(body, &me); err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}

		for _, role := range me.Data.Roles {
			if role.Name == "admin" || role.Name == "superadmin" {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	}
}
