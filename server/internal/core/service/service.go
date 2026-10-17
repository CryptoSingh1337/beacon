package service

import (
	evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
)

type Dependencies struct {
	Engine *evalengine.EvaluationEngine
}

func New(deps Dependencies) port.Services {
	return port.Services{
		Evaluator: NewEvaluator(deps.Engine),
	}
}
