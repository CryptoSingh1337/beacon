package evaluation_engine

import (
	"container/list"
	"sync"

	"github.com/CryptoSingh1337/beacon/evaluation-engine/internal/rules"
)

type EvaluationEngine struct {
	mu               sync.Mutex
	maxCompiledRules int
	cache            map[string]*list.Element
	recent           *list.List
}

func NewEngine(maxCompiledRules int) *EvaluationEngine {
	return &EvaluationEngine{
		maxCompiledRules: max(maxCompiledRules, 0),
		cache:            make(map[string]*list.Element),
		recent:           list.New(),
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
	if cached := engine.cached(rule); cached != nil {
		return cached, nil
	}
	compiledRule, err := rules.CompileRule(rule)
	if err != nil {
		return nil, err
	}
	engine.keep(compiledRule)
	return compiledRule, nil
}

func (engine *EvaluationEngine) cached(rule Rule) *rules.CompiledRule {
	engine.mu.Lock()
	defer engine.mu.Unlock()
	element, ok := engine.cache[rule.Id]
	if !ok {
		return nil
	}
	compiledRule := element.Value.(*rules.CompiledRule)
	if compiledRule.Version() != rule.Version {
		return nil
	}
	engine.recent.MoveToFront(element)
	return compiledRule
}

func (engine *EvaluationEngine) keep(compiledRule *rules.CompiledRule) {
	engine.mu.Lock()
	defer engine.mu.Unlock()
	if element, ok := engine.cache[compiledRule.Id()]; ok {
		element.Value = compiledRule
		engine.recent.MoveToFront(element)
	} else {
		engine.cache[compiledRule.Id()] = engine.recent.PushFront(compiledRule)
	}
	for engine.recent.Len() > engine.maxCompiledRules {
		oldest := engine.recent.Remove(engine.recent.Back()).(*rules.CompiledRule)
		delete(engine.cache, oldest.Id())
	}
}
