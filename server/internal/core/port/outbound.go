package port

import "context"

type EvaluationEngine interface {
	Evaluate(ctx context.Context, rule string, data map[string]any) (bool, error)
}
