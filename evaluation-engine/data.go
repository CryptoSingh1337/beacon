package evalengine

import (
	"fmt"
	"reflect"
	"strings"
)

func resolve(data map[string]any, path string) (any, error) {
	var current any = data
	for part := range strings.SplitSeq(path, ".") {
		object, ok := current.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("cannot resolve %q: %q is not an object: %w", path, part, ErrTypeMismatch)
		}
		value, exists := object[part]
		if !exists {
			return nil, fmt.Errorf("%w: %s", ErrUnknownIdentifier, path)
		}
		current = value
	}
	return current, nil
}

func numberAt(data map[string]any, path string) (float64, error) {
	value, err := resolve(data, path)
	if err != nil {
		return 0, err
	}
	number, ok := toFloat64(value)
	if !ok {
		return 0, mismatch(path, "a number", value)
	}
	return number, nil
}

func stringAt(data map[string]any, path string) (string, error) {
	value, err := resolve(data, path)
	if err != nil {
		return "", err
	}
	text, ok := value.(string)
	if !ok {
		return "", mismatch(path, "a string", value)
	}
	return text, nil
}

func booleanAt(data map[string]any, path string) (bool, error) {
	value, err := resolve(data, path)
	if err != nil {
		return false, err
	}
	boolean, ok := value.(bool)
	if !ok {
		return false, mismatch(path, "a boolean", value)
	}
	return boolean, nil
}

func numbersAt(data map[string]any, path string) ([]float64, error) {
	list, err := listAt(data, path)
	if err != nil {
		return nil, err
	}
	numbers := make([]float64, list.Len())
	for i := range numbers {
		element := list.Index(i).Interface()
		number, ok := toFloat64(element)
		if !ok {
			return nil, mismatch(fmt.Sprintf("%s[%d]", path, i), "a number", element)
		}
		numbers[i] = number
	}
	return numbers, nil
}

func stringsAt(data map[string]any, path string) ([]string, error) {
	list, err := listAt(data, path)
	if err != nil {
		return nil, err
	}
	texts := make([]string, list.Len())
	for i := range texts {
		element := list.Index(i).Interface()
		text, ok := element.(string)
		if !ok {
			return nil, mismatch(fmt.Sprintf("%s[%d]", path, i), "a string", element)
		}
		texts[i] = text
	}
	return texts, nil
}

func listAt(data map[string]any, path string) (reflect.Value, error) {
	value, err := resolve(data, path)
	if err != nil {
		return reflect.Value{}, err
	}
	list := reflect.ValueOf(value)
	if list.Kind() != reflect.Slice && list.Kind() != reflect.Array {
		return reflect.Value{}, mismatch(path, "an array", value)
	}
	return list, nil
}

func mismatch(path string, want string, value any) error {
	return fmt.Errorf("variable %s: %w: expected %s, got %T", path, ErrTypeMismatch, want, value)
}

func toFloat64(value any) (float64, bool) {
	switch v := value.(type) {
	case int:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	}
	return 0, false
}

func containsAll[T comparable](actual, expected []T) bool {
	present := setOf(actual)
	for _, value := range expected {
		if _, ok := present[value]; !ok {
			return false
		}
	}
	return true
}

func setOf[T comparable](values []T) map[T]struct{} {
	set := make(map[T]struct{}, len(values))
	for _, value := range values {
		set[value] = struct{}{}
	}
	return set
}

func anyValues[T any](values []T) []any {
	result := make([]any, len(values))
	for i, value := range values {
		result[i] = value
	}
	return result
}
