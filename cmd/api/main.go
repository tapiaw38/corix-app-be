package main

import (
	"database/sql"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/tapiaw38/corix-app-be/internal/adapters/datasources/repositories"
	"github.com/tapiaw38/corix-app-be/internal/adapters/web"
	"github.com/tapiaw38/corix-app-be/internal/platform/appcontext"
	"github.com/tapiaw38/corix-app-be/internal/platform/config"
	"github.com/tapiaw38/corix-app-be/internal/platform/database"
	"github.com/tapiaw38/corix-app-be/internal/platform/device"
	"github.com/tapiaw38/corix-app-be/internal/usecases"
)

func main() {
	if err := initConfig(); err != nil {
		panic(err)
	}
	if err := run(); err != nil {
		panic(err)
	}
}

func run() error {
	configService := config.GetConfigService()

	db, err := database.GetSQLClientInstance()
	if err != nil {
		return err
	}
	defer func(db *sql.DB) {
		if err := db.Close(); err != nil {
			log.Printf("error closing db: %v", err)
		}
	}(db)

	if err := database.Makemigration(); err != nil {
		return err
	}

	if configService.ServerConfig.GinMode == config.DebugMode {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	app := gin.Default()
	ginCfg := cors.DefaultConfig()
	ginCfg.AllowOrigins = []string{"*"}
	ginCfg.AllowMethods = []string{"*"}
	ginCfg.AllowHeaders = []string{"*"}
	ginCfg.ExposeHeaders = []string{"*"}
	app.Use(cors.New(ginCfg))

	repos := repositories.NewRepositories(db)
	contextFactory := appcontext.NewFactory(repos, &configService)
	useCases := usecases.CreateUsecases(contextFactory)

	deviceStore := device.NewStore()
	web.RegisterApplicationRoutes(app, useCases, deviceStore)

	return app.Run(":" + configService.ServerConfig.Port)
}
