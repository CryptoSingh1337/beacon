package application

import (
	"context"
	"log/slog"
	"time"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/port"
)

const healthCheckTimeout = 2 * time.Second

type HealthApplicationService struct {
	database port.Database
}

func NewHealthApplicationService(database port.Database) *HealthApplicationService {
	return &HealthApplicationService{database: database}
}

func (s *HealthApplicationService) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, healthCheckTimeout)
	defer cancel()
	if err := s.database.Ping(ctx); err != nil {
		slog.WarnContext(ctx, "Database ping failed", "error", err)
		return domain.ErrDatabaseUnreachable
	}
	return nil
}
