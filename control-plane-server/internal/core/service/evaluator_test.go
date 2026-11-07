package service

import (
	"context"
	"errors"
	"testing"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/core/domain"
)

func TestEvaluate_RefusesSegments(t *testing.T) {
	svc := NewEvaluatorDomainService(&fakeEngine{})
	for _, rule := range []string{`in segment "beta"`, `Rider.age > 20 or in segment "beta"`} {
		if _, err := svc.Evaluate(context.Background(), domain.EvaluateQuery{Rule: rule, Data: map[string]any{"Rider": map[string]any{"age": 40}}}); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("Evaluate(%q) err = %v, want %v", rule, err, domain.ErrInvalidInput)
		}
	}
	if _, err := svc.Evaluate(context.Background(), domain.EvaluateQuery{Rule: `Rider.age >`}); !errors.Is(err, domain.ErrInvalidRule) {
		t.Fatalf("malformed rule err = %v, want %v", err, domain.ErrInvalidRule)
	}
	if _, err := svc.Evaluate(context.Background(), domain.EvaluateQuery{Rule: `Rider.age > 20`}); err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
}
