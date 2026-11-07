package rules

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestCompile_SegmentReference(t *testing.T) {
	valid := []string{
		`in segment "beta-riders"`,
		`in segment "beta-riders" and Rider.age > 20`,
		`Rider.city == "Pune" or in segment "vip"`,
		`not(in segment "staff")`,
		`(in segment "a" or in segment "b") and not(in segment "c")`,
		`in segment ""`,
		`segment == "gold"`,
		`Rider.segment == "gold" and segment.tier > 1`,
	}
	for _, expression := range valid {
		t.Run(expression, func(t *testing.T) {
			if _, err := Compile(expression); err != nil {
				t.Fatalf("Compile(%q): unexpected error: %v", expression, err)
			}
		})
	}

	invalid := []struct {
		expression string
		wantErr    string
	}{
		{`in other "x"`, "in must be followed by segment, one of or all of, not other"},
		{`in Rider.segment "x"`, "not Rider.segment"},
		{`in segment x`, "line 1:11"},
		{`in segment`, "line 1:10"},
		{`in segment "beta\x2driders"`, `segment key "beta\x2driders" can't contain escapes`},
		{`in segment "a\"b"`, `can't contain escapes`},
		{`in segment "x" == true`, "line 1:15"},
	}
	for _, tt := range invalid {
		t.Run(tt.expression, func(t *testing.T) {
			_, err := Compile(tt.expression)
			if !errors.Is(err, ErrSyntax) || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Compile(%q) error = %v, want ErrSyntax containing %q", tt.expression, err, tt.wantErr)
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
			rule, err := Compile(tt.expression)
			if err != nil {
				t.Fatalf("Compile(%q): unexpected error: %v", tt.expression, err)
			}
			if got := rule.Segments(); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Segments() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExpression_AttributesSkipSegments(t *testing.T) {
	rule, err := Compile(`in segment "beta" and Rider.age > 20 or not(in segment "staff")`)
	if err != nil {
		t.Fatal(err)
	}
	want := []Attribute{{"Rider.age", AttributeNumber, []any{20.0}}}
	if got := rule.Attributes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Attributes() = %+v, want %+v", got, want)
	}
}

func TestCompiledRule_EvaluateSegments(t *testing.T) {
	compile := func(expression string) *CompiledRule {
		t.Helper()
		rule, err := CompileRule(Rule{Expression: expression})
		if err != nil {
			t.Fatalf("CompileRule(%q): %v", expression, err)
		}
		return rule
	}
	segments := map[string]*CompiledRule{
		"pune":     compile(`Rider.city == "Pune"`),
		"everyone": compile(``),
		"plan":     compile(`Rider.plan == "pro"`),
		"nested":   compile(`in segment "pune"`),
	}
	broken := errors.New("broken")
	lookup := func(key string) (*CompiledRule, error) {
		if key == "broken" {
			return nil, broken
		}
		return segments[key], nil
	}
	data := map[string]any{"Rider": map[string]any{"city": "Pune", "age": 40}}

	tests := []struct {
		name       string
		expression string
		lookup     SegmentLookup
		want       bool
		wantErr    error
		wantText   string
	}{
		{"matches", `in segment "pune"`, lookup, true, nil, ""},
		{"with a comparison", `in segment "pune" and Rider.age > 50`, lookup, false, nil, ""},
		{"not", `not(in segment "pune")`, lookup, false, nil, ""},
		{"empty segment matches everyone", `in segment "everyone"`, lookup, true, nil, ""},
		{"unknown segment", `in segment "vip"`, lookup, false, ErrUnknownSegment, "unknown segment: vip"},
		{"no segments", `in segment "pune"`, nil, false, ErrUnknownSegment, "unknown segment: pune"},
		{"short circuit skips the segment", `Rider.age > 20 or in segment "vip"`, nil, true, nil, ""},
		{"segment error keeps its sentinel", `in segment "plan"`, lookup, false, ErrUnknownIdentifier, `segment "plan": unknown identifier: Rider.plan`},
		{"lookup error", `in segment "broken"`, lookup, false, broken, `segment "broken": broken`},
		{"segments can't nest", `in segment "nested"`, lookup, false, ErrUnknownSegment, `segment "nested": unknown segment: pune`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := compile(tt.expression).Evaluate(data, tt.lookup)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Fatalf("Evaluate = %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
			if tt.wantText != "" && err.Error() != tt.wantText {
				t.Fatalf("error = %q, want %q", err.Error(), tt.wantText)
			}
		})
	}
}
