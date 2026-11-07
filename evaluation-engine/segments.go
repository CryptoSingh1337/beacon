package evalengine

import "fmt"

type segmentSet map[string]*loadedSegment

type loadedSegment struct {
	expression *expression
	err        error
	evaluated  bool
	matched    bool
	matchErr   error
}

func (set segmentSet) add(key string, compiled *expression, err error) {
	if err == nil && len(compiled.segments) > 0 {
		err = fmt.Errorf("%w: %s: a segment can't refer to another segment", ErrUnknownSegment, compiled.segments[0])
	}
	if err != nil {
		err = fmt.Errorf("segment %q: %w", key, err)
	}
	set[key] = &loadedSegment{expression: compiled, err: err}
}

func (set segmentSet) check(keys []string) error {
	for _, key := range keys {
		if _, err := set.find(key); err != nil {
			return err
		}
	}
	return nil
}

func (set segmentSet) find(key string) (*loadedSegment, error) {
	segment := set[key]
	switch {
	case segment == nil:
		return nil, fmt.Errorf("%w: %s", ErrUnknownSegment, key)
	case segment.err != nil:
		return nil, segment.err
	}
	return segment, nil
}

func (set segmentSet) evaluate(key string, data map[string]any) (bool, error) {
	segment, err := set.find(key)
	if err != nil {
		return false, err
	}
	if !segment.evaluated {
		segment.matched, segment.matchErr = segment.expression.evaluate(data, nil)
		if segment.matchErr != nil {
			segment.matchErr = fmt.Errorf("segment %q: %w", key, segment.matchErr)
		}
		segment.evaluated = true
	}
	return segment.matched, segment.matchErr
}
