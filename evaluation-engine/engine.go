package evaluation_engine

import (
	"sync"

	"github.com/CryptoSingh1337/beacon/evaluation-engine/internal/rules"
)

type EvaluationEngine struct {
	mu    sync.RWMutex
	cache map[string]*rules.CompiledRule
}

func NewEngine() *EvaluationEngine {
	return &EvaluationEngine{
		cache: make(map[string]*rules.CompiledRule),
	}
}

func (engine *EvaluationEngine) Evaluate(list []Rule, data map[string]any) Evaluation {
	evaluation := Evaluation{Rules: make([]RuleResult, 0, len(list))}
	for _, rule := range list {
		compiledRule, err := engine.compile(rule)
		result := RuleResult{Id: rule.Id, Err: err}
		if err == nil {
			result.Matched, result.Err = compiledRule.Evaluate(data)
		}
		evaluation.Rules = append(evaluation.Rules, result)
		if result.Matched {
			evaluation.Matched, evaluation.RuleId = true, rule.Id
			return evaluation
		}
	}
	return evaluation
}

func (engine *EvaluationEngine) Validate(expression string) error {
	_, err := rules.Compile(expression)
	return err
}

func (engine *EvaluationEngine) Attributes(expression string) ([]Attribute, error) {
	compiled, err := rules.Compile(expression)
	if err != nil {
		return nil, err
	}
	return compiled.Attributes(), nil
}

func (engine *EvaluationEngine) Rollout(rollout Rollout, data map[string]any) RolloutResult {
	return rules.EvaluateRollout(rollout, data)
}

func (engine *EvaluationEngine) compile(rule Rule) (*rules.CompiledRule, error) {
	if rule.Id == "" {
		return rules.CompileRule(rule)
	}
	engine.mu.RLock()
	cached, ok := engine.cache[rule.Id]
	engine.mu.RUnlock()
	if ok && cached.Version() == rule.Version {
		return cached, nil
	}
	compiledRule, err := rules.CompileRule(rule)
	if err != nil {
		return nil, err
	}
	engine.mu.Lock()
	engine.cache[rule.Id] = compiledRule
	engine.mu.Unlock()
	return compiledRule, nil
}
