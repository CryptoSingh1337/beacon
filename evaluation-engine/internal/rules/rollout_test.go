package rules

import (
	"errors"
	"fmt"
	"testing"
)

func rider(id any) map[string]any {
	return map[string]any{"Rider": map[string]any{"id": id}}
}

func TestEvaluateRollout_SameBucketEveryTime(t *testing.T) {
	rollout := Rollout{Seed: "new-checkout", Attribute: "Rider.id", Percentage: 50}
	first := EvaluateRollout(rollout, rider("r_81ac"))
	if first.Err != nil || first.Bucket < 0 || first.Bucket >= rolloutBuckets {
		t.Fatalf("first = %+v, want a bucket in [0, %d)", first, rolloutBuckets)
	}
	for range 100 {
		if got := EvaluateRollout(rollout, rider("r_81ac")); got != first {
			t.Fatalf("got %+v, want %+v", got, first)
		}
	}
}

func TestEvaluateRollout_SeedsGiveIndependentBuckets(t *testing.T) {
	same := 0
	for i := range 1000 {
		data := rider(fmt.Sprintf("rider-%d", i))
		a := EvaluateRollout(Rollout{Seed: "new-checkout", Attribute: "Rider.id"}, data)
		b := EvaluateRollout(Rollout{Seed: "fare-estimate", Attribute: "Rider.id"}, data)
		if a.Bucket == b.Bucket {
			same++
		}
	}
	if same > 5 {
		t.Fatalf("%d of 1000 riders share a bucket across two flags, want almost none", same)
	}
}

func TestEvaluateRollout_SplitsNearThePercentage(t *testing.T) {
	for _, percentage := range []float64{1, 10, 25, 50, 90} {
		included := 0
		for i := range 10000 {
			if EvaluateRollout(Rollout{Seed: "new-checkout", Attribute: "Rider.id", Percentage: percentage}, rider(fmt.Sprintf("rider-%d", i))).Included {
				included++
			}
		}
		want := int(percentage * 100)
		if included < want-300 || included > want+300 {
			t.Fatalf("%v%%: %d of 10000 included, want about %d", percentage, included, want)
		}
	}
}

func TestEvaluateRollout_RaisingThePercentageOnlyAdds(t *testing.T) {
	for i := range 2000 {
		data := rider(fmt.Sprintf("rider-%d", i))
		low := EvaluateRollout(Rollout{Seed: "new-checkout", Attribute: "Rider.id", Percentage: 10}, data)
		high := EvaluateRollout(Rollout{Seed: "new-checkout", Attribute: "Rider.id", Percentage: 20}, data)
		if low.Included && !high.Included {
			t.Fatalf("rider-%d is in at 10%% but not at 20%%", i)
		}
	}
}

func TestEvaluateRollout_Bounds(t *testing.T) {
	for i := range 1000 {
		data := rider(fmt.Sprintf("rider-%d", i))
		if EvaluateRollout(Rollout{Seed: "s", Attribute: "Rider.id", Percentage: 0}, data).Included {
			t.Fatalf("rider-%d is in at 0%%", i)
		}
		if !EvaluateRollout(Rollout{Seed: "s", Attribute: "Rider.id", Percentage: 100}, data).Included {
			t.Fatalf("rider-%d is out at 100%%", i)
		}
	}
}

func TestEvaluateRollout_TwoDecimals(t *testing.T) {
	for i := range 20000 {
		got := EvaluateRollout(Rollout{Seed: "s", Attribute: "Rider.id", Percentage: 0.01}, rider(fmt.Sprintf("rider-%d", i)))
		if got.Included != (got.Bucket == 0) {
			t.Fatalf("bucket %d included = %v at 0.01%%, want only bucket 0", got.Bucket, got.Included)
		}
	}
}

func TestEvaluateRollout_NumbersBucketByValue(t *testing.T) {
	rollout := Rollout{Seed: "new-checkout", Attribute: "Rider.id", Percentage: 50}
	want := EvaluateRollout(rollout, rider("42"))
	for _, value := range []any{42, int32(42), int64(42), float32(42), 42.0} {
		if got := EvaluateRollout(rollout, rider(value)); got != want {
			t.Fatalf("%T 42 = %+v, want %+v", value, got, want)
		}
	}
	if got := EvaluateRollout(rollout, rider(4.5)); got == want {
		t.Fatalf("4.5 landed with 42: %+v", got)
	}
}

func TestEvaluateRollout_Errors(t *testing.T) {
	tests := []struct {
		name string
		data map[string]any
		want error
	}{
		{"missing", map[string]any{"Rider": map[string]any{}}, ErrUnknownIdentifier},
		{"boolean", rider(true), ErrTypeMismatch},
		{"list", rider([]any{"a"}), ErrTypeMismatch},
		{"null", rider(nil), ErrTypeMismatch},
		{"not an object", map[string]any{"Rider": "r_81ac"}, ErrTypeMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EvaluateRollout(Rollout{Seed: "s", Attribute: "Rider.id", Percentage: 100}, tt.data)
			if got.Included || !errors.Is(got.Err, tt.want) {
				t.Fatalf("got %+v, want not included with %v", got, tt.want)
			}
		})
	}
}
