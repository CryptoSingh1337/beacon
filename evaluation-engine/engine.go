package evalengine

import (
	"errors"
	"log/slog"
	"slices"
)

var (
	ErrSyntax            = errors.New("syntax error")
	ErrUnknownIdentifier = errors.New("unknown identifier")
	ErrTypeMismatch      = errors.New("type mismatch")
	ErrUnknownSegment    = errors.New("unknown segment")
)

type Input struct {
	Rules    []Rule
	Segments []Segment
	Rollout  *Rollout
	Data     map[string]any
}

type Rule struct {
	Id         string
	Expression string
}

type Segment struct {
	Key        string
	Expression string
}

type Rollout struct {
	Seed       string
	Attribute  string
	Percentage float64
}

type Evaluation struct {
	Matched bool
	RuleId  string
	Rules   []RuleResult
	Rollout *RolloutResult
}

type RuleResult struct {
	Id      string
	Matched bool
	Err     error
}

type RolloutResult struct {
	Bucket   int
	Included bool
	Err      error
}

type Inspection struct {
	Attributes []Attribute
	Segments   []string
}

type Attribute struct {
	Path   string
	Type   AttributeType
	Values []any
}

type AttributeType string

const (
	AttributeNumber     AttributeType = "NUMBER"
	AttributeString     AttributeType = "STRING"
	AttributeBoolean    AttributeType = "BOOLEAN"
	AttributeNumberList AttributeType = "NUMBER_LIST"
	AttributeStringList AttributeType = "STRING_LIST"
)

type Engine struct {
	compiled *cache
}

func New(maxCompiled int) *Engine {
	return &Engine{compiled: newCache(maxCompiled)}
}

func (engine *Engine) Inspect(expression string) (Inspection, error) {
	compiled, err := engine.compiled.compile(expression)
	if err != nil {
		return Inspection{}, err
	}
	return Inspection{Attributes: compiled.attributes(), Segments: slices.Clone(compiled.segments)}, nil
}

func (engine *Engine) Evaluate(input Input) Evaluation {
	evaluation := Evaluation{Rules: make([]RuleResult, 0, len(input.Rules))}
	segments := engine.loadSegments(input.Segments)
	for _, rule := range input.Rules {
		result := RuleResult{Id: rule.Id}
		compiled, err := engine.expression(rule.Expression)
		if err == nil {
			result.Matched, err = compiled.evaluate(input.Data, segments)
		}
		result.Err = err
		slog.Debug("rule evaluated", "id", rule.Id, "matched", result.Matched, "error", err)
		evaluation.Rules = append(evaluation.Rules, result)
		if result.Matched {
			evaluation.Matched, evaluation.RuleId = true, rule.Id
			break
		}
	}
	if input.Rollout != nil {
		rollout := evaluateRollout(*input.Rollout, input.Data)
		evaluation.Rollout = &rollout
	}
	return evaluation
}

func (engine *Engine) loadSegments(segments []Segment) segmentSet {
	if len(segments) == 0 {
		return nil
	}
	set := make(segmentSet, len(segments))
	for _, segment := range segments {
		if _, seen := set[segment.Key]; seen {
			continue
		}
		compiled, err := engine.expression(segment.Expression)
		set.add(segment.Key, compiled, err)
	}
	return set
}

func (engine *Engine) expression(text string) (*expression, error) {
	if text == "" {
		return everyone, nil
	}
	return engine.compiled.compile(text)
}
