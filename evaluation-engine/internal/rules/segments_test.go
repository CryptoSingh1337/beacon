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
		`Rider.segments == "gold"`,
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
		{`in other "x"`, "line 1:3"},
		{`segment == "gold"`, "line 1:0"},
		{`Rider.segment == "gold"`, "Rider.segment uses a reserved word"},
		{`segment.tier > 1`, "segment.tier uses a reserved word"},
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
	broken := errors.New("broken")
	load := func() *SegmentSet {
		set := NewSegmentSet()
		for key, expression := range map[string]string{
			"pune":     `Rider.city == "Pune"`,
			"everyone": ``,
			"plan":     `Rider.plan == "pro"`,
			"nested":   `Rider.age > 20 or in segment "pune"`,
		} {
			rule, err := CompileSegment(Segment{Key: key, Expression: expression})
			set.Add(key, rule, err)
		}
		set.Add("broken", nil, broken)
		return set
	}
	data := map[string]any{"Rider": map[string]any{"city": "Pune", "age": 40}}

	tests := []struct {
		name       string
		expression string
		segments   *SegmentSet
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
			got, err := compile(tt.expression).Evaluate(data, tt.segments)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Fatalf("Evaluate = %v, %v, want %v, %v", got, err, tt.want, tt.wantErr)
			}
			if tt.wantText != "" && err.Error() != tt.wantText {
				t.Fatalf("error = %q, want %q", err.Error(), tt.wantText)
			}
		})
	}
}

func TestCompileSegment(t *testing.T) {
	segment, err := CompileSegment(Segment{Id: "s", Key: "adults", Expression: `Rider.age > 18`, Version: 2})
	if err != nil || segment.Id() != "s" || segment.Version() != 2 {
		t.Fatalf("CompileSegment = %+v, %v, want segment s at version 2", segment, err)
	}
	if _, err := CompileSegment(Segment{Key: "adults", Expression: `Rider.age >`}); !errors.Is(err, ErrSyntax) {
		t.Fatalf("CompileSegment error = %v, want %v", err, ErrSyntax)
	}
	_, err = CompileSegment(Segment{Key: "outer", Expression: `Rider.age > 18 or not(in segment "inner")`})
	if !errors.Is(err, ErrUnknownSegment) || err.Error() != "unknown segment: inner: a segment can't refer to another segment" {
		t.Fatalf("CompileSegment error = %v, want %v naming inner", err, ErrUnknownSegment)
	}
}

func TestSegmentSet_EvaluatesEachSegmentOnce(t *testing.T) {
	compile := func(expression string) *CompiledRule {
		t.Helper()
		rule, err := CompileRule(Rule{Expression: expression})
		if err != nil {
			t.Fatalf("CompileRule(%q): %v", expression, err)
		}
		return rule
	}
	set := NewSegmentSet()
	set.Add("adults", compile(`Rider.age > 18`), nil)
	data := map[string]any{"Rider": map[string]any{"age": 40}}

	if got, err := compile(`in segment "adults" and not(not(in segment "adults"))`).Evaluate(data, set); !got || err != nil {
		t.Fatalf("Evaluate = %v, %v, want true", got, err)
	}
	set.byKey["adults"].rule = compile(`Rider.age > 50`)
	if got, err := compile(`in segment "adults"`).Evaluate(data, set); !got || err != nil {
		t.Fatalf("second rule = %v, %v, want the first result reused", got, err)
	}
	fresh := NewSegmentSet()
	fresh.Add("adults", compile(`Rider.age > 50`), nil)
	if got, err := compile(`in segment "adults"`).Evaluate(data, fresh); got || err != nil {
		t.Fatalf("new set = %v, %v, want the segment evaluated again", got, err)
	}
}
