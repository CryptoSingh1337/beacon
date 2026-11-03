package rules

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
)

const rolloutBuckets = 10000

type Rollout struct {
	Seed       string
	Attribute  string
	Percentage float64
}

type RolloutResult struct {
	Bucket   int
	Included bool
	Err      error
}

func EvaluateRollout(rollout Rollout, data map[string]any) RolloutResult {
	value, err := resolve(data, rollout.Attribute)
	if err != nil {
		return RolloutResult{Err: err}
	}
	identifier, err := identifierText(rollout.Attribute, value)
	if err != nil {
		return RolloutResult{Err: err}
	}
	sum := sha256.Sum256([]byte(rollout.Seed + ":" + identifier))
	bucket := int(binary.BigEndian.Uint64(sum[:8]) % rolloutBuckets)
	threshold := int(math.Round(rollout.Percentage * rolloutBuckets / 100))
	return RolloutResult{Bucket: bucket, Included: bucket < threshold}
}

func identifierText(path string, value any) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case int:
		return strconv.FormatInt(int64(v), 10), nil
	case int32:
		return strconv.FormatInt(int64(v), 10), nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32), nil
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	default:
		return "", fmt.Errorf("%w: %s must be a string or a number, got %T", ErrTypeMismatch, path, value)
	}
}
