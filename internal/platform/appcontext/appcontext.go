package appcontext

import (
	"github.com/tapiaw38/coren-app-be/internal/adapters/datasources/repositories"
	"github.com/tapiaw38/coren-app-be/internal/platform/config"
)

type Context struct {
	Repositories  *repositories.Repositories
	ConfigService *config.ConfigurationService
}

type Option func(*Context)
type Factory func(opts ...Option) *Context

func NewFactory(
	repos *repositories.Repositories,
	configService *config.ConfigurationService,
) Factory {
	return func(opts ...Option) *Context {
		return &Context{
			Repositories:  repos,
			ConfigService: configService,
		}
	}
}
