package rules

import (
	"fmt"
	"log/slog"
)

type SegmentSet struct {
	byKey map[string]*loadedSegment
}

type loadedSegment struct {
	rule      *CompiledRule
	err       error
	evaluated bool
	matched   bool
	matchErr  error
}

func NewSegmentSet() *SegmentSet {
	return &SegmentSet{byKey: map[string]*loadedSegment{}}
}

func (set *SegmentSet) Has(key string) bool {
	_, ok := set.byKey[key]
	return ok
}

func (set *SegmentSet) Add(key string, rule *CompiledRule, err error) {
	if err != nil {
		err = fmt.Errorf("segment %q: %w", key, err)
	}
	set.byKey[key] = &loadedSegment{rule: rule, err: err}
}

func (set *SegmentSet) check(keys []string) error {
	for _, key := range keys {
		if _, err := set.find(key); err != nil {
			return err
		}
	}
	return nil
}

func (set *SegmentSet) find(key string) (*loadedSegment, error) {
	var segment *loadedSegment
	if set != nil {
		segment = set.byKey[key]
	}
	switch {
	case segment == nil:
		return nil, fmt.Errorf("%w: %s", ErrUnknownSegment, key)
	case segment.err != nil:
		return nil, segment.err
	}
	return segment, nil
}

func (set *SegmentSet) evaluate(key string, data map[string]any) (bool, error) {
	segment, err := set.find(key)
	if err != nil {
		return false, err
	}
	if !segment.evaluated {
		segment.matched, segment.matchErr = segment.rule.Evaluate(data, nil)
		if segment.matchErr != nil {
			segment.matchErr = fmt.Errorf("segment %q: %w", key, segment.matchErr)
		}
		segment.evaluated = true
		slog.Debug("segment evaluated", "key", key, "result", segment.matched)
	}
	return segment.matched, segment.matchErr
}

func (r *Expression) Segments() []string {
	return appendSegments([]string{}, r.root)
}

func appendSegments(keys []string, n node) []string {
	switch n := n.(type) {
	case orNode:
		for _, operand := range n.operands {
			keys = appendSegments(keys, operand)
		}
	case andNode:
		for _, operand := range n.operands {
			keys = appendSegments(keys, operand)
		}
	case notNode:
		keys = appendSegments(keys, n.operand)
	case segmentNode:
		keys = append(keys, n.key)
	}
	return keys
}
