package evaluation_engine

import (
	"github.com/CryptoSingh1337/beacon/evaluation-engine/internal/rules"
)

type EvaluationEngine struct {
	compiledRules    *compiledCache
	compiledSegments *compiledCache
}

func NewEngine(maxCompiledRules int) *EvaluationEngine {
	return &EvaluationEngine{
		compiledRules:    newCompiledCache(maxCompiledRules),
		compiledSegments: newCompiledCache(maxCompiledRules),
	}
}

func (engine *EvaluationEngine) Evaluate(list []Rule, segments []Segment, data map[string]any) Evaluation {
	evaluation := Evaluation{Rules: make([]RuleResult, 0, len(list))}
	loaded := engine.loadSegments(segments)
	for _, rule := range list {
		compiledRule, err := engine.compiledRules.compile(rule.Id, rule.Version, func() (*rules.CompiledRule, error) {
			return rules.CompileRule(rule)
		})
		result := RuleResult{Id: rule.Id, Err: err}
		if err == nil {
			result.Matched, result.Err = compiledRule.Evaluate(data, loaded)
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

func (engine *EvaluationEngine) loadSegments(segments []Segment) *rules.SegmentSet {
	if len(segments) == 0 {
		return nil
	}
	loaded := rules.NewSegmentSet()
	for _, segment := range segments {
		if loaded.Has(segment.Key) {
			continue
		}
		compiled, err := engine.compiledSegments.compile(segment.Id, segment.Version, func() (*rules.CompiledRule, error) {
			return rules.CompileSegment(segment)
		})
		loaded.Add(segment.Key, compiled, err)
	}
	return loaded
}
