package evaluation_engine

import (
	"github.com/CryptoSingh1337/beacon/evaluation-engine/internal/rules"
)

type EvaluationEngine struct {
	cache map[string]*rules.Rule
}

func NewEngine() *EvaluationEngine {
	return &EvaluationEngine{
		cache: make(map[string]*rules.Rule),
	}
}

func (engine *EvaluationEngine) Evaluate(expression string, data map[string]any) (bool, error) {
	rule, err := rules.Compile(expression)
	if err != nil {
		return false, err
	}
	result, err := rule.Evaluate(data)
	if err != nil {
		return false, err
	}
	return result, nil
}

func (engine *EvaluationEngine) Validate(expression string) error {
	_, err := rules.Compile(expression)
	return err
}
