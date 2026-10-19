package application

import (
	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
	"github.com/CryptoSingh1337/beacon/server/internal/core/service"
)

type Dependencies struct {
	DomainServices service.Services
}

func New(deps Dependencies) port.Services {
	return port.Services{
		EvaluatorService: NewEvaluatorApplicationService(deps.DomainServices.Evaluator),
	}
}
