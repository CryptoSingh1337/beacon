package rules

import (
	"reflect"
	"strings"
	"testing"
)

func TestExpression_Attributes(t *testing.T) {
	outOfRange := "1" + strings.Repeat("0", 400)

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
		{"invalid escape skipped", `Rider.city in one of ["\q", "Bangalore"]`, []Attribute{{"Rider.city", AttributeString, []any{"Bangalore"}}}},
		{"out of range skipped", `Rider.age > ` + outOfRange, []Attribute{{"Rider.age", AttributeNumber, []any{}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := Compile(tt.expression)
			if err != nil {
				t.Fatalf("Compile(%q): unexpected error: %v", tt.expression, err)
			}
			if got := rule.Attributes(); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Attributes() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
