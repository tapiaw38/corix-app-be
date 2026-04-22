package repositories

import (
	"database/sql"

	"github.com/tapiaw38/coren-app-be/internal/adapters/datasources/repositories/credit"
	"github.com/tapiaw38/coren-app-be/internal/adapters/datasources/repositories/user_profile"
)

type Repositories struct {
	UserProfile user_profile.Repository
	Credit      credit.Repository
}

func NewRepositories(db *sql.DB) *Repositories {
	return &Repositories{
		UserProfile: user_profile.NewRepository(db),
		Credit:      credit.NewRepository(db),
	}
}
