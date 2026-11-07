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
		maxCompiledRules: maxCompiledRules,
		cache:            make(map[string]*list.Element),
		recent:           list.New(),
	}
}

func (engine *EvaluationEngine) Evaluate(list []Rule, segments []Segment, data map[string]any) Evaluation {
	evaluation := Evaluation{Rules: make([]RuleResult, 0, len(list))}
	var lookup rules.SegmentLookup
	if len(segments) > 0 {
		lookup = engine.segmentLookup(segments)
	}
	for _, rule := range list {
		compiledRule, err := engine.compile(rule)
		result := RuleResult{Id: rule.Id, Err: err}
		if err == nil {
			result.Matched, result.Err = compiledRule.Evaluate(data, lookup)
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

func (engine *EvaluationEngine) Segments(expression string) ([]string, error) {
	compiled, err := rules.Compile(expression)
	if err != nil {
		return nil, err
	}
	return compiled.Segments(), nil
}

func (engine *EvaluationEngine) Rollout(rollout Rollout, data map[string]any) RolloutResult {
	return rules.EvaluateRollout(rollout, data)
}

type compiledSegment struct {
	rule *rules.CompiledRule
	err  error
}

func (engine *EvaluationEngine) segmentLookup(segments []Segment) rules.SegmentLookup {
	compiled := make(map[string]compiledSegment, len(segments))
	return func(key string) (*rules.CompiledRule, error) {
		if found, ok := compiled[key]; ok {
			return found.rule, found.err
		}
		for _, segment := range segments {
			if segment.Key == key {
				rule, err := engine.compile(Rule{Id: segment.Id, Expression: segment.Expression, Version: segment.Version})
				compiled[key] = compiledSegment{rule: rule, err: err}
				return rule, err
			}
		}
		return nil, nil
	}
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
	if engine.recent.Len() > engine.maxCompiledRules {
		oldest := engine.recent.Remove(engine.recent.Back()).(*rules.CompiledRule)
		delete(engine.cache, oldest.Id())
	}
}
