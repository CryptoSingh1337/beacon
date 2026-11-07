package evalengine

import (
	"errors"
	"reflect"
	"testing"
)

func riderData() map[string]any {
	return map[string]any{
		"Rider": map[string]any{
			"age":    40,
			"rating": 4.5,
			"trips":  int64(120),
			"score":  float32(-2.5),
			"city":   "Bangalore",
			"gender": "MALE",
			"note":   `Bangalore "Central"`,
			"phone":  nil,
			"active": true,
			"banned": false,
			"vip":    "true",
			"slots":  []int{9, 18},
			"tags":   []string{"vip", "new"},
			"labels": []any{"a", "b"},
			"address": map[string]any{
				"city":    "Bangalore",
				"pincode": "560001",
			},
		},
	}
}

func TestExpression_Evaluate(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		want       bool
	}{
		{"gt true", `Rider.age > 30`, true},
		{"gt false", `Rider.age > 40`, false},
		{"lt true", `Rider.age < 50`, true},
		{"lt false", `Rider.age < 40`, false},
		{"gte equal", `Rider.age >= 40`, true},
		{"gte false", `Rider.age >= 41`, false},
		{"lte equal", `Rider.age <= 40`, true},
		{"lte false", `Rider.age <= 39`, false},
		{"eq true", `Rider.age == 40`, true},
		{"eq false", `Rider.age == 41`, false},
		{"eq int vs decimal constant", `Rider.age == 40.0`, true},
		{"float64 value", `Rider.rating > 4.25`, true},
		{"float64 eq", `Rider.rating == 4.5`, true},
		{"int64 value", `Rider.trips >= 120`, true},
		{"float32 value", `Rider.score == -2.5`, true},
		{"negative constant", `Rider.age > -1`, true},

		{"string eq true", `Rider.city == "Bangalore"`, true},
		{"string eq false", `Rider.city == "Delhi"`, false},
		{"string eq case-sensitive", `Rider.city == "BANGALORE"`, false},
		{"string empty", `Rider.city == ""`, false},
		{"string escaped quotes", `Rider.note == "Bangalore \"Central\""`, true},
		{"nested identifier", `Rider.address.city == "Bangalore"`, true},
		{"numeric-looking string", `Rider.address.pincode == "560001"`, true},
		{"boolean-looking string", `Rider.vip == "true"`, true},

		{"boolean eq true", `Rider.active == true`, true},
		{"boolean eq false", `Rider.active == false`, false},
		{"boolean false value", `Rider.banned == false`, true},
		{"boolean false value against true", `Rider.banned == true`, false},
		{"boolean inside and", `Rider.active == true and Rider.age > 30`, true},
		{"boolean inside not", `not(Rider.banned == true)`, true},

		{"and true", `Rider.age == 40 and Rider.city == "Bangalore"`, true},
		{"and first false", `Rider.age == 20 and Rider.city == "Bangalore"`, false},
		{"and last false", `Rider.age == 40 and Rider.city == "Delhi"`, false},
		{"and three", `Rider.age == 40 and Rider.city == "Bangalore" and Rider.gender == "MALE"`, true},

		{"or first true", `Rider.age == 40 or Rider.city == "Delhi"`, true},
		{"or last true", `Rider.age == 20 or Rider.city == "Bangalore"`, true},
		{"or both false", `Rider.age == 20 or Rider.city == "Delhi"`, false},
		{"or three", `Rider.age == 20 or Rider.city == "Delhi" or Rider.gender == "MALE"`, true},

		{"not true", `not(Rider.age > 60)`, true},
		{"not false", `not(Rider.age > 30)`, false},
		{"double not", `not(not(Rider.city == "Bangalore"))`, true},
		{"not over or", `not(Rider.age == 20 or Rider.city == "Delhi")`, true},

		{"and binds tighter than or", `Rider.age == 20 and Rider.city == "Delhi" or Rider.gender == "MALE"`, true},
		{"and binds tighter than or (right)", `Rider.gender == "MALE" or Rider.age == 20 and Rider.city == "Delhi"`, true},
		{"parentheses override precedence", `Rider.age == 20 and (Rider.city == "Delhi" or Rider.gender == "MALE")`, false},
		{"parentheses", `(Rider.age == 40)`, true},
		{"nested parentheses", `((Rider.age == 40) and (Rider.city == "Bangalore"))`, true},
		{"combined", `Rider.age == 40 and Rider.city == "Bangalore" and not(Rider.age > 60)`, true},

		{"in one of number match", `Rider.age in one of [18, 40, 60]`, true},
		{"in one of number no match", `Rider.age in one of [18, 60]`, false},
		{"in one of single number", `Rider.age in one of [40]`, true},
		{"in one of int vs decimal constant", `Rider.age in one of [40.0]`, true},
		{"in one of float64 value", `Rider.rating in one of [4, 4.5]`, true},
		{"in one of int64 value", `Rider.trips in one of [120]`, true},
		{"in one of float32 value", `Rider.score in one of [-2.5]`, true},
		{"in one of string match", `Rider.city in one of ["Delhi", "Bangalore"]`, true},
		{"in one of string no match", `Rider.city in one of ["Delhi", "Mumbai"]`, false},
		{"in one of string case-sensitive", `Rider.city in one of ["BANGALORE"]`, false},
		{"in one of escaped quotes", `Rider.note in one of ["x", "Bangalore \"Central\""]`, true},
		{"in one of numeric-looking string", `Rider.address.pincode in one of ["560001"]`, true},
		{"in one of inside and", `Rider.age > 30 and Rider.city in one of ["Bangalore"]`, true},
		{"in one of inside or", `Rider.age > 60 or Rider.gender in one of ["MALE", "FEMALE"]`, true},
		{"in one of inside not", `not(Rider.city in one of ["Delhi", "Mumbai"])`, true},

		{"in all of number match", `Rider.slots in all of [9, 18]`, true},
		{"in all of number any order", `Rider.slots in all of [18, 9]`, true},
		{"in all of number subset", `Rider.slots in all of [9]`, true},
		{"in all of number missing value", `Rider.slots in all of [9, 21]`, false},
		{"in all of number superset", `Rider.slots in all of [9, 18, 21]`, false},
		{"in all of string match", `Rider.tags in all of ["vip", "new"]`, true},
		{"in all of string any order", `Rider.tags in all of ["new", "vip"]`, true},
		{"in all of string subset", `Rider.tags in all of ["vip"]`, true},
		{"in all of string missing value", `Rider.tags in all of ["vip", "old"]`, false},
		{"in all of string case-sensitive", `Rider.tags in all of ["VIP", "new"]`, false},
		{"in all of string any slice", `Rider.labels in all of ["b", "a"]`, true},

		{"and short-circuit skips missing", `Rider.age == 20 and Rider.missing > 1`, false},
		{"or short-circuit skips missing", `Rider.age == 40 or Rider.missing > 1`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := compile(tt.expression)
			if err != nil {
				t.Fatalf("compile(%q): unexpected error: %v", tt.expression, err)
			}
			got, err := rule.evaluate(riderData(), nil)
			if err != nil {
				t.Fatalf("Evaluate(%q): unexpected error: %v", tt.expression, err)
			}
			if got != tt.want {
				t.Fatalf("Evaluate(%q) = %v, want %v", tt.expression, got, tt.want)
			}
		})
	}
}

func TestExpression_Evaluate_Error(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		want       error
	}{
		{"unknown identifier", `Rider.missing > 1`, ErrUnknownIdentifier},
		{"unknown root", `Driver.age > 1`, ErrUnknownIdentifier},
		{"path through non-object", `Rider.age.value > 1`, ErrTypeMismatch},
		{"path through nil", `Rider.phone.number == "1"`, ErrTypeMismatch},
		{"number operator on string", `Rider.city > 1`, ErrTypeMismatch},
		{"number operator on nil", `Rider.phone == 1`, ErrTypeMismatch},
		{"number operator on object", `Rider.address > 1`, ErrTypeMismatch},
		{"string comparison on number", `Rider.age == "40"`, ErrTypeMismatch},
		{"string comparison on nil", `Rider.phone == "123"`, ErrTypeMismatch},
		{"string comparison on object", `Rider.address == "Bangalore"`, ErrTypeMismatch},
		{"string comparison on boolean", `Rider.active == "true"`, ErrTypeMismatch},
		{"number operator on boolean", `Rider.active == 1`, ErrTypeMismatch},
		{"boolean comparison unknown identifier", `Rider.missing == true`, ErrUnknownIdentifier},
		{"boolean comparison on boolean-looking string", `Rider.vip == true`, ErrTypeMismatch},
		{"boolean comparison on number", `Rider.age == false`, ErrTypeMismatch},
		{"boolean comparison on nil", `Rider.phone == true`, ErrTypeMismatch},
		{"boolean comparison on object", `Rider.address == true`, ErrTypeMismatch},
		{"in one of strings on boolean", `Rider.active in one of ["true"]`, ErrTypeMismatch},
		{"in all of strings on boolean", `Rider.active in all of ["true"]`, ErrTypeMismatch},
		{"in one of unknown identifier", `Rider.missing in one of [1]`, ErrUnknownIdentifier},
		{"in one of numbers on string", `Rider.city in one of [1, 2]`, ErrTypeMismatch},
		{"in one of numbers on nil", `Rider.phone in one of [1]`, ErrTypeMismatch},
		{"in one of strings on number", `Rider.age in one of ["40"]`, ErrTypeMismatch},
		{"in one of strings on nil", `Rider.phone in one of ["123"]`, ErrTypeMismatch},
		{"in one of strings on object", `Rider.address in one of ["Bangalore"]`, ErrTypeMismatch},
		{"in all of unknown identifier", `Rider.missing in all of [1]`, ErrUnknownIdentifier},
		{"in all of numbers on scalar", `Rider.age in all of [40]`, ErrTypeMismatch},
		{"in all of numbers on string slice", `Rider.tags in all of [1, 2]`, ErrTypeMismatch},
		{"in all of strings on scalar", `Rider.city in all of ["Bangalore"]`, ErrTypeMismatch},
		{"in all of strings on number slice", `Rider.slots in all of ["9", "18"]`, ErrTypeMismatch},
		{"in all of strings on nil", `Rider.phone in all of ["123"]`, ErrTypeMismatch},
		{"error inside not", `not(Rider.missing > 1)`, ErrUnknownIdentifier},
		{"error inside parentheses", `(Rider.missing > 1)`, ErrUnknownIdentifier},
		{"error on and right side", `Rider.age == 40 and Rider.missing > 1`, ErrUnknownIdentifier},
		{"error on or left side", `Rider.missing > 1 or Rider.age == 40`, ErrUnknownIdentifier},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := compile(tt.expression)
			if err != nil {
				t.Fatalf("compile(%q): unexpected error: %v", tt.expression, err)
			}
			got, err := rule.evaluate(riderData(), nil)
			if err == nil {
				t.Fatalf("Evaluate(%q) = %v, expected error", tt.expression, got)
			}
			if got {
				t.Fatalf("Evaluate(%q) = true alongside error %v, want false", tt.expression, err)
			}
			if !errors.Is(err, tt.want) {
				t.Fatalf("Evaluate(%q): error %v does not wrap %v", tt.expression, err, tt.want)
			}
		})
	}
}

func TestExpression_Evaluate_NilData(t *testing.T) {
	rule, err := compile(`Rider.age > 1`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rule.evaluate(nil, nil); err == nil {
		t.Fatal("Evaluate(nil): expected error, got nil")
	}
}

func TestExpression_Evaluate_Reusable(t *testing.T) {
	rule, err := compile(`Rider.age >= 18`)
	if err != nil {
		t.Fatal(err)
	}
	for age, want := range map[int]bool{10: false, 18: true, 40: true} {
		got, err := rule.evaluate(map[string]any{"Rider": map[string]any{"age": age}}, nil)
		if err != nil {
			t.Fatalf("age %d: unexpected error: %v", age, err)
		}
		if got != want {
			t.Fatalf("age %d: got %v, want %v", age, got, want)
		}
	}
}

func TestExpression_ErrorMessages(t *testing.T) {
	tests := []struct {
		expression string
		want       string
	}{
		{`Rider.city > 1`, "variable Rider.city: type mismatch: expected a number, got string"},
		{`Rider.age == "40"`, "variable Rider.age: type mismatch: expected a string, got int"},
		{`Rider.vip == true`, "variable Rider.vip: type mismatch: expected a boolean, got string"},
		{`Rider.city in all of ["a"]`, "variable Rider.city: type mismatch: expected an array, got string"},
		{`Rider.labels in all of [1]`, "variable Rider.labels[0]: type mismatch: expected a number, got string"},
		{`Rider.slots in all of ["9"]`, "variable Rider.slots[0]: type mismatch: expected a string, got int"},
		{`Rider.missing > 1`, "unknown identifier: Rider.missing"},
	}
	for _, tt := range tests {
		t.Run(tt.expression, func(t *testing.T) {
			_, err := mustCompile(t, tt.expression).evaluate(riderData(), nil)
			if err == nil || err.Error() != tt.want {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestExpression_Attributes(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		want       []Attribute
	}{
		{"gt", `Rider.age > 20`, []Attribute{{"Rider.age", AttributeNumber, []any{20.0}}}},
		{"lt", `Rider.age < 20.5`, []Attribute{{"Rider.age", AttributeNumber, []any{20.5}}}},
		{"gte", `Rider.age >= -3`, []Attribute{{"Rider.age", AttributeNumber, []any{-3.0}}}},
		{"lte", `Rider.age <= 60`, []Attribute{{"Rider.age", AttributeNumber, []any{60.0}}}},
		{"number eq", `Rider.age == 40`, []Attribute{{"Rider.age", AttributeNumber, []any{40.0}}}},
		{"string eq", `Rider.city == "Bangalore"`, []Attribute{{"Rider.city", AttributeString, []any{"Bangalore"}}}},
		{"boolean true", `Rider.active == true`, []Attribute{{"Rider.active", AttributeBoolean, []any{true}}}},
		{"boolean false", `Rider.active == false`, []Attribute{{"Rider.active", AttributeBoolean, []any{false}}}},
		{"boolean-looking string", `Rider.active == "true"`, []Attribute{{"Rider.active", AttributeString, []any{"true"}}}},
		{"escaped string", `Rider.note == "Bangalore \"Central\""`, []Attribute{{"Rider.note", AttributeString, []any{`Bangalore "Central"`}}}},
		{"in one of numbers", `Rider.age in one of [18, 21]`, []Attribute{{"Rider.age", AttributeNumber, []any{18.0, 21.0}}}},
		{"in one of strings", `Rider.city in one of ["BANGALORE", "DELHI"]`, []Attribute{{"Rider.city", AttributeString, []any{"BANGALORE", "DELHI"}}}},
		{"in all of numbers", `Rider.slots in all of [9, 18]`, []Attribute{{"Rider.slots", AttributeNumberList, []any{9.0, 18.0}}}},
		{"in all of strings", `Rider.tags in all of ["vip", "new"]`, []Attribute{{"Rider.tags", AttributeStringList, []any{"vip", "new"}}}},
		{"nested path", `Rider.address.city == "Bangalore"`, []Attribute{{"Rider.address.city", AttributeString, []any{"Bangalore"}}}},
		{"source order", `(Rider.age > 20 or not(Rider.city == "Delhi")) and Rider.tags in all of ["vip"] and Rider.active == true`, []Attribute{
			{"Rider.age", AttributeNumber, []any{20.0}},
			{"Rider.city", AttributeString, []any{"Delhi"}},
			{"Rider.tags", AttributeStringList, []any{"vip"}},
			{"Rider.active", AttributeBoolean, []any{true}},
		}},
		{"repeated", `Rider.age > 20 and Rider.age < 60`, []Attribute{
			{"Rider.age", AttributeNumber, []any{20.0}},
			{"Rider.age", AttributeNumber, []any{60.0}},
		}},
		{"segments are skipped", `in segment "beta" and Rider.age > 20 or not(in segment "staff")`, []Attribute{
			{"Rider.age", AttributeNumber, []any{20.0}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mustCompile(t, tt.expression).attributes(); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("attributes() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestExpression_Segments(t *testing.T) {
	tests := []struct {
		expression string
		want       []string
	}{
		{`Rider.age > 20`, []string{}},
		{`in segment "beta-riders"`, []string{"beta-riders"}},
		{`(in segment "a" or Rider.age > 1) and not(in segment "b") and in segment "a"`, []string{"a", "b", "a"}},
		{`Rider.plan == "beta-riders"`, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.expression, func(t *testing.T) {
			if got := mustCompile(t, tt.expression).segments; !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("segments = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExpression_EvaluateSegments(t *testing.T) {
	broken := errors.New("broken")
	load := func() segmentSet {
		set := segmentSet{}
		for key, text := range map[string]string{
			"pune":   `Rider.city == "Pune"`,
			"plan":   `Rider.plan == "pro"`,
			"nested": `Rider.age > 20 or in segment "pune"`,
		} {
			compiled, err := compile(text)
			set.add(key, compiled, err)
		}
		set.add("everyone", everyone, nil)
		set.add("broken", nil, broken)
		return set
	}
	data := map[string]any{"Rider": map[string]any{"city": "Pune", "age": 40}}

	tests := []struct {
		name       string
		expression string
		segments   segmentSet
		want       bool
		wantErr    error
		wantText   string
	}{
		{"matches", `in segment "pune"`, load(), true, nil, ""},
		{"with a comparison", `in segment "pune" and Rider.age > 50`, load(), false, nil, ""},
		{"not", `not(in segment "pune")`, load(), false, nil, ""},
		{"empty segment matches everyone", `in segment "everyone"`, load(), true, nil, ""},
		{"unknown segment", `in segment "vip"`, load(), false, ErrUnknownSegment, "unknown segment: vip"},
		{"no segments", `in segment "pune"`, nil, false, ErrUnknownSegment, "unknown segment: pune"},
		{"unknown segment fails whatever the data", `Rider.age > 20 or in segment "vip"`, load(), false, ErrUnknownSegment, "unknown segment: vip"},
		{"segment error keeps its sentinel", `in segment "plan"`, load(), false, ErrUnknownIdentifier, `segment "plan": unknown identifier: Rider.plan`},
		{"segment data error is skipped by or", `Rider.age > 20 or in segment "plan"`, load(), true, nil, ""},
		{"load error fails whatever the data", `Rider.age > 20 or in segment "broken"`, load(), false, broken, `segment "broken": broken`},
		{"segments can't nest", `Rider.age > 20 or in segment "nested"`, load(), false, ErrUnknownSegment, `segment "nested": unknown segment: pune: a segment can't refer to another segment`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := mustCompile(t, tt.expression).evaluate(data, tt.segments)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Fatalf("evaluate = %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
			if tt.wantText != "" && err.Error() != tt.wantText {
				t.Fatalf("error = %q, want %q", err.Error(), tt.wantText)
			}
		})
	}
}

func TestSegmentSet_EvaluatesEachSegmentOnce(t *testing.T) {
	set := segmentSet{}
	set.add("adults", mustCompile(t, `Rider.age > 18`), nil)
	data := map[string]any{"Rider": map[string]any{"age": 40}}

	if got, err := mustCompile(t, `in segment "adults" and not(not(in segment "adults"))`).evaluate(data, set); !got || err != nil {
		t.Fatalf("evaluate = %v, %v, want true", got, err)
	}
	set["adults"].expression = mustCompile(t, `Rider.age > 50`)
	if got, err := mustCompile(t, `in segment "adults"`).evaluate(data, set); !got || err != nil {
		t.Fatalf("second rule = %v, %v, want the first result reused", got, err)
	}
	fresh := segmentSet{}
	fresh.add("adults", mustCompile(t, `Rider.age > 50`), nil)
	if got, err := mustCompile(t, `in segment "adults"`).evaluate(data, fresh); got || err != nil {
		t.Fatalf("new set = %v, %v, want the segment evaluated again", got, err)
	}
}

func mustCompile(t *testing.T, text string) *expression {
	t.Helper()
	compiled, err := compile(text)
	if err != nil {
		t.Fatalf("compile(%q): %v", text, err)
	}
	return compiled
}
