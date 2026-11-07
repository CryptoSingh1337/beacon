package rules

import (
	"fmt"
	"log/slog"
	"reflect"
	"strings"
)

func resolve(data map[string]any, path string) (any, error) {
	var current any = data

	for part := range strings.SplitSeq(path, ".") {
		obj, ok := current.(map[string]any)
		if !ok {
			return nil, fmt.Errorf(
				"cannot resolve %q: %q is not an object: %w",
				path, part, ErrTypeMismatch,
			)
		}

		value, exists := obj[part]
		if !exists {
			return nil, fmt.Errorf("%w: %s", ErrUnknownIdentifier, path)
		}

		current = value
	}
	return current, nil
}

func (n orNode) evaluate(in scope) (bool, error) {
	for _, operand := range n.operands {
		value, err := operand.evaluate(in)
		if err != nil {
			return false, err
		}
		if value {
			return true, nil
		}
	}
	return false, nil
}

func (n andNode) evaluate(in scope) (bool, error) {
	for _, operand := range n.operands {
		value, err := operand.evaluate(in)
		if err != nil || !value {
			return false, err
		}
	}
	return true, nil
}

func (n notNode) evaluate(in scope) (bool, error) {
	value, err := n.operand.evaluate(in)
	if err != nil {
		return false, err
	}
	return !value, nil
}

func (n segmentNode) evaluate(in scope) (bool, error) {
	var segment *CompiledRule
	if in.segments != nil {
		var err error
		if segment, err = in.segments(n.key); err != nil {
			return false, fmt.Errorf("segment %q: %w", n.key, err)
		}
	}
	if segment == nil {
		return false, fmt.Errorf("%w: %s", ErrUnknownSegment, n.key)
	}
	result, err := segment.Evaluate(in.data, nil)
	if err != nil {
		return false, fmt.Errorf("segment %q: %w", n.key, err)
	}
	slog.Debug("segment", "key", n.key, "result", result)
	return result, nil
}

func (n numberComparison) evaluate(in scope) (bool, error) {
	raw, err := resolve(in.data, n.path)
	if err != nil {
		return false, err
	}

	actual, err := toFloat64(raw)
	if err != nil {
		return false, fmt.Errorf("variable %s: %w: %w", n.path, ErrTypeMismatch, err)
	}

	var result bool
	switch n.operator {
	case ">":
		result = actual > n.value
	case "<":
		result = actual < n.value
	case ">=":
		result = actual >= n.value
	case "<=":
		result = actual <= n.value
	case "==":
		result = actual == n.value
	}

	slog.Debug("number comparison",
		"identifier", n.path,
		"actual", actual,
		"operator", n.operator,
		"expected", n.value,
		"result", result,
	)
	return result, nil
}

func (n stringComparison) evaluate(in scope) (bool, error) {
	actual, err := resolve(in.data, n.path)
	if err != nil {
		return false, err
	}

	value, ok := actual.(string)
	if !ok {
		return false, fmt.Errorf(
			"variable %s must be a string, got %T: %w",
			n.path, actual, ErrTypeMismatch,
		)
	}

	result := value == n.value
	slog.Debug("string comparison",
		"identifier", n.path,
		"actual", value,
		"expected", n.value,
		"result", result,
	)
	return result, nil
}

func (n booleanComparison) evaluate(in scope) (bool, error) {
	actual, err := resolve(in.data, n.path)
	if err != nil {
		return false, err
	}

	value, ok := actual.(bool)
	if !ok {
		return false, fmt.Errorf(
			"variable %s must be a boolean, got %T: %w",
			n.path, actual, ErrTypeMismatch,
		)
	}

	result := value == n.value
	slog.Debug("boolean comparison",
		"identifier", n.path,
		"actual", value,
		"expected", n.value,
		"result", result,
	)
	return result, nil
}

func (n numberOneOf) evaluate(in scope) (bool, error) {
	raw, err := resolve(in.data, n.path)
	if err != nil {
		return false, err
	}

	value, err := toFloat64(raw)
	if err != nil {
		return false, fmt.Errorf("variable %s: %w: %w", n.path, ErrTypeMismatch, err)
	}

	_, result := n.set[value]
	slog.Debug("in one of comparison",
		"identifier", n.path,
		"actual", value,
		"expected", n.values,
		"result", result,
	)
	return result, nil
}

func (n stringOneOf) evaluate(in scope) (bool, error) {
	raw, err := resolve(in.data, n.path)
	if err != nil {
		return false, err
	}

	value, ok := raw.(string)
	if !ok {
		return false, fmt.Errorf(
			"variable %s must be a string, got %T: %w",
			n.path, raw, ErrTypeMismatch,
		)
	}

	_, result := n.set[value]
	slog.Debug("in one of comparison",
		"identifier", n.path,
		"actual", value,
		"expected", n.values,
		"result", result,
	)
	return result, nil
}

func (n numberAllOf) evaluate(in scope) (bool, error) {
	raw, err := resolve(in.data, n.path)
	if err != nil {
		return false, err
	}

	value, err := toFloat64Slice(raw)
	if err != nil {
		return false, fmt.Errorf("variable %s: %w: %w", n.path, ErrTypeMismatch, err)
	}

	result := containsAll(value, n.values)
	slog.Debug("in all of comparison",
		"identifier", n.path,
		"actual", value,
		"expected", n.values,
		"result", result,
	)
	return result, nil
}

func (n stringAllOf) evaluate(in scope) (bool, error) {
	raw, err := resolve(in.data, n.path)
	if err != nil {
		return false, err
	}

	value, err := toStringSlice(raw)
	if err != nil {
		return false, fmt.Errorf("variable %s: %w: %w", n.path, ErrTypeMismatch, err)
	}

	result := containsAll(value, n.values)
	slog.Debug("in all of comparison",
		"identifier", n.path,
		"actual", value,
		"expected", n.values,
		"result", result,
	)
	return result, nil
}

func toFloat64(value any) (float64, error) {
	switch v := value.(type) {
	case int:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case float32:
		return float64(v), nil
	case float64:
		return v, nil
	default:
		return 0, fmt.Errorf("expected a number, got %T", value)
	}
}

func toFloat64Slice(value any) ([]float64, error) {
	v := reflect.ValueOf(value)
	if !v.IsValid() || (v.Kind() != reflect.Slice && v.Kind() != reflect.Array) {
		return nil, fmt.Errorf("expected an array or slice, got %T", value)
	}
	result := make([]float64, v.Len())
	for i := 0; i < v.Len(); i++ {
		n, err := toFloat64(v.Index(i).Interface())
		if err != nil {
			return nil, fmt.Errorf("element at index %d: %w", i, err)
		}
		result[i] = n
	}
	return result, nil
}

func toStringSlice(value any) ([]string, error) {
	v := reflect.ValueOf(value)
	if !v.IsValid() || (v.Kind() != reflect.Slice && v.Kind() != reflect.Array) {
		return nil, fmt.Errorf("expected an array or slice, got %T", value)
	}
	result := make([]string, v.Len())
	for i := 0; i < v.Len(); i++ {
		element := v.Index(i).Interface()
		s, ok := element.(string)
		if !ok {
			return nil, fmt.Errorf("element at index %d: expected a string, got %T", i, element)
		}
		result[i] = s
	}
	return result, nil
}

func containsAll[T comparable](actual, expected []T) bool {
	present := setOf(actual)
	for _, v := range expected {
		if _, ok := present[v]; !ok {
			return false
		}
	}
	return true
}
