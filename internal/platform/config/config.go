package config

var configService *ConfigurationService

const (
	ReleaseMode GinModeServer = "release"
	DebugMode   GinModeServer = "debug"
)

type (
	GinModeServer string

	ConfigurationService struct {
		AppName        string
		ServerConfig   ServerConfig
		DBConfig       DBConfig
		ServicesConfig ServicesConfig
	}

	ServerConfig struct {
		GinMode   GinModeServer
		Port      string
		JWTSecret string
	}

	DBConfig struct {
		DatabaseURL string
	}

	ServicesConfig struct {
		AuthAPIURL string
	}
)

func InitConfigService(cfg *ConfigurationService) {
	if configService == nil {
		configService = cfg
	}
}

func GetConfigService() ConfigurationService {
	return *configService
}
