package postgres

import (
	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repositories struct {
	UserRepository         port.UserRepository
	UserIdentityRepository port.UserIdentityRepository
}

func New(pool *pgxpool.Pool) Repositories {
	return Repositories{
		UserRepository:         NewUserRepository(pool),
		UserIdentityRepository: NewUserIdentityRepository(pool),
	}
}
