package port

import "context"

type Services struct {
	Evaluator RuleEvaluator
}

type RuleEvaluator interface {
	Evaluate(ctx context.Context, rule string, data map[string]any) (bool, error)
}
