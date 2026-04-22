package web

import (
	"github.com/gin-gonic/gin"
	adminhandler "github.com/tapiaw38/corix-app-be/internal/adapters/web/handlers/admin"
	devicehandler "github.com/tapiaw38/corix-app-be/internal/adapters/web/handlers/device"
	userhandler "github.com/tapiaw38/corix-app-be/internal/adapters/web/handlers/user"
	"github.com/tapiaw38/corix-app-be/internal/adapters/web/middlewares"
	devicestore "github.com/tapiaw38/corix-app-be/internal/platform/device"
	"github.com/tapiaw38/corix-app-be/internal/usecases"
)

func RegisterApplicationRoutes(app *gin.Engine, useCases *usecases.Usecases, store *devicestore.Store) {
	r := app.Group("/")

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// Public device auth endpoints (no JWT required)
	r.POST("auth/device/request", devicehandler.NewRequestHandler(store))
	r.GET("auth/device/poll", devicehandler.NewPollHandler(store))

	r.Use(middlewares.AuthorizationMiddleware())

	r.POST("users/me/bootstrap", userhandler.NewBootstrapHandler(useCases.UserProfile.CreateOrGetUsecase))
	r.GET("users/me/license", userhandler.NewGetLicenseHandler(useCases.License.VerifyUsecase))

	// Device confirm requires JWT (user must be logged in from the browser)
	r.POST("auth/device/confirm", devicehandler.NewConfirmHandler(store))

	admin := r.Group("admin")
	admin.Use(middlewares.RequireAdmin())
	{
		admin.GET("users", adminhandler.NewListUsersHandler(useCases.UserProfile.ListUsecase))
		admin.GET("users/:user_id", adminhandler.NewGetUserHandler(useCases.UserProfile.GetUsecase))
		admin.PATCH("users/:user_id/block", adminhandler.NewBlockUserHandler(useCases.UserProfile.BlockUsecase))
		admin.PATCH("users/:user_id/free-trial", adminhandler.NewExtendFreeTrialHandler(useCases.UserProfile.ExtendFreeTrialUsecase))
	}
}
