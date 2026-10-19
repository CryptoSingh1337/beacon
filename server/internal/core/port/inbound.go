package port

import (
	"context"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

type Services struct {
	EvaluatorService EvaluatorService
}

type EvaluatorService interface {
	Evaluate(ctx context.Context, query domain.EvaluateQuery) (bool, error)
}

type AuthService interface {
	SignIn(ctx context.Context, query domain.SignInQuery) (string, string, error)
	SignUp(ctx context.Context, command domain.SignUpCommand) (domain.User, error)
}
