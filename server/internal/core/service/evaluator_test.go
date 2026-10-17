package service

import (
	"context"
	"errors"
	"testing"

	evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name string
		rule string
		data map[string]any
		want bool
	}{
		{
			"true",
			`Rider.city == "Bangalore" and Rider.age > 20`,
			map[string]any{"Rider": map[string]any{"city": "Bangalore", "age": 40}},
			true,
		},
		{
			"false",
			`Rider.age > 50`,
			map[string]any{"Rider": map[string]any{"age": 40}},
			false,
		},
		{
			"nested and decimal",
			`Rider.address.city == "BLR" and Rider.rating >= 4.5`,
			map[string]any{"Rider": map[string]any{"address": map[string]any{"city": "BLR"}, "rating": 4.5}},
			true,
		},
	}
	s := NewEvaluator(evalengine.NewEngine())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.Evaluate(context.Background(), tt.rule, tt.data)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("result = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvaluate_Error(t *testing.T) {
	tests := []struct {
		name string
		rule string
		data map[string]any
		want error
	}{
		{"syntax error", `Rider.age >`, map[string]any{}, domain.ErrInvalidRule},
		{"unknown identifier", `Rider.age > 1`, map[string]any{"Rider": map[string]any{}}, domain.ErrInvalidData},
		{"missing data", `Rider.age > 1`, nil, domain.ErrInvalidData},
		{"type mismatch", `Rider.age > 1`, map[string]any{"Rider": map[string]any{"age": "forty"}}, domain.ErrInvalidData},
	}
	s := NewEvaluator(evalengine.NewEngine())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.Evaluate(context.Background(), tt.rule, tt.data)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if got {
				t.Fatal("result = true, want false")
			}
		})
	}
}
