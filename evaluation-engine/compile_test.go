package evalengine

import (
	"errors"
	"strings"
	"testing"

	"github.com/antlr4-go/antlr/v4"

	ruleparser "github.com/CryptoSingh1337/beacon/evaluation-engine/internal/parser"
)

func TestCompile_ValidExpression(t *testing.T) {
	valid := []string{
		`Rider.age > 20`,
		`Rider.city == "BANGALORE"`,
		`Rider.city == "Bangalore \"Central\""`,
		`Rider.age >= 18`,
		`Rider.age <= 60`,
		`Rider.age > 20 and Rider.age < 60`,
		`Rider.age > 20 or Rider.age < 18`,
		`not(Rider.gender == "MALE")`,
		`(Rider.age > 20)`,
		`(Rider.age > 20 or Rider.age < 18) and Rider.active == true`,
		`Rider.city == "BANGALORE" and Rider.age > 20 and not(Rider.gender == "MALE")`,
		`Rider.age > 20 and Rider.age < 60 and Rider.gender == "MALE"`,
		`not(not(Rider.active == true))`,
		`Rider.active == false`,
		`Rider.active == "true"`,
		`Rider.age > 20.5`,
		`Rider.address.city == "BANGALORE"`,
		`Rider.age > -20`,
	}
	for _, expression := range valid {
		t.Run(expression, func(t *testing.T) {
			rule, err := compile(expression)
			if err != nil {
				t.Fatalf("compile(%q): unexpected error: %v", expression, err)
			}
			if rule == nil || rule.root == nil {
				t.Fatalf("compile(%q): expected a compiled rule, got nil", expression)
			}
		})
	}
}

func TestCompile_InvalidExpression(t *testing.T) {
	invalid := []string{
		``,
		`not Rider.active == true`,
		`Rider.age >`,
		`== 20`,
		`Rider.age >< 20`,
		`Rider.age => 20`,
		`Rider.age = 20`,
		`Rider.age != 20`,
		`Rider.age > 20 and`,
		`and Rider.age > 20`,
		`Rider.age > 20 or or Rider.age < 18`,
		`(Rider.age > 20`,
		`Rider.age > 20)`,
		`()`,
		`not`,
		`Rider.age > 20 Rider.city == "BANGALORE"`,
		`Rider.age > 20 > 10`,
		`Rider.city == BANGALORE`,
		`Rider.city > BANGALORE`,
		`Rider.active > true`,
		`Rider.active == True`,
		`true == Rider.active`,
	}
	for _, expression := range invalid {
		t.Run(expression, func(t *testing.T) {
			_, err := compile(expression)
			if err == nil {
				t.Fatalf("compile(%q): expected error, got nil", expression)
			}
			if !errors.Is(err, ErrSyntax) {
				t.Fatalf("compile(%q): error %v does not wrap ErrSyntax", expression, err)
			}
		})
	}
}

func TestCompile_InvalidLiteral(t *testing.T) {
	outOfRange := "1" + strings.Repeat("0", 400)

	tests := []struct {
		name       string
		expression string
		wantErr    string
	}{
		{"number out of range", `Rider.age > ` + outOfRange, outOfRange + " is out of range"},
		{"string invalid escape", `Rider.city == "\q"`, `"\q" has an invalid escape`},
		{"in one of number out of range", `Rider.age in one of [` + outOfRange + `, 40]`, outOfRange + " is out of range"},
		{"in one of string invalid escape", `Rider.city in one of ["\q", "Bangalore"]`, `"\q" has an invalid escape`},
		{"in all of number out of range", `Rider.slots in all of [` + outOfRange + `, 9]`, outOfRange + " is out of range"},
		{"in all of string invalid escape", `Rider.tags in all of ["\q", "vip"]`, `"\q" has an invalid escape`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compile(tt.expression)
			if !errors.Is(err, ErrSyntax) || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("compile(%q) error = %v, want ErrSyntax containing %q", tt.expression, err, tt.wantErr)
			}
		})
	}
}

func parsedComparison(t *testing.T, expression string) ruleparser.IComparisonContext {
	t.Helper()
	lexer := ruleparser.NewRuleLexer(antlr.NewInputStream(expression))
	root := ruleparser.NewRuleParser(antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)).Root()
	or := root.Or_expr().(*ruleparser.OrExpressionContext)
	and := or.And_expr(0).(*ruleparser.AndExpressionContext)
	return and.Unary_expr(0).(*ruleparser.ComparisonExpressionContext).Comparison()
}

func TestBuild_UnsupportedContext(t *testing.T) {
	number := parsedComparison(t, `Rider.age > 1`).(*ruleparser.NumberComparisonContext)
	oneOf := parsedComparison(t, `Rider.age in one of [40]`).(*ruleparser.InOneOfComparisonContext)
	allOf := parsedComparison(t, `Rider.slots in all of [9]`).(*ruleparser.InAllOfComparisonContext)

	tests := []struct {
		name  string
		build func() (node, error)
	}{
		{"or", func() (node, error) { return buildOr(ruleparser.NewEmptyOr_exprContext()) }},
		{"and", func() (node, error) { return buildAnd(ruleparser.NewEmptyAnd_exprContext()) }},
		{"unary", func() (node, error) { return buildUnary(ruleparser.NewEmptyUnary_exprContext()) }},
		{"comparison", func() (node, error) { return buildComparison(ruleparser.NewEmptyComparisonContext()) }},
		{"number without an operator", func() (node, error) {
			ctx := ruleparser.NewNumberComparisonContext(nil, ruleparser.NewEmptyComparisonContext())
			ctx.AddTokenNode(number.VARIABLE().GetSymbol())
			ctx.AddTokenNode(number.NUMBER().GetSymbol())
			return buildComparison(ctx)
		}},
		{"in one of without numbers or strings", func() (node, error) {
			ctx := ruleparser.NewInOneOfComparisonContext(nil, ruleparser.NewEmptyComparisonContext())
			ctx.AddTokenNode(oneOf.VARIABLE().GetSymbol())
			ctx.AddChild(ruleparser.NewEmptyArray_valueContext())
			return buildComparison(ctx)
		}},
		{"in all of without numbers or strings", func() (node, error) {
			ctx := ruleparser.NewInAllOfComparisonContext(nil, ruleparser.NewEmptyComparisonContext())
			ctx.AddTokenNode(allOf.VARIABLE().GetSymbol())
			ctx.AddChild(ruleparser.NewEmptyArray_valueContext())
			return buildComparison(ctx)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := tt.build(); err == nil {
				t.Fatalf("build = %+v, want an error", got)
			}
		})
	}
}

func TestCompile_CollapsesSingleOperands(t *testing.T) {
	rule, err := compile(`((Rider.age > 20))`)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := rule.root.(numberComparison); !ok {
		t.Fatalf("root = %#v, want the comparison itself", rule.root)
	}
}

func TestCompile_ReservedWordInPath(t *testing.T) {
	_, err := compile(`Rider.age > 20 and Rider.true == true`)
	if !errors.Is(err, ErrSyntax) || !strings.Contains(err.Error(), "line 1:19 Rider.true uses a reserved word") {
		t.Fatalf("err = %v, want ErrSyntax naming Rider.true", err)
	}
}

func TestCompile_Limits(t *testing.T) {
	nested := func(open string, depth int) string {
		return strings.Repeat(open, depth) + `Rider.age > 20` + strings.Repeat(")", depth)
	}
	stringOfLength := func(length int) string {
		prefix := `Rider.name == "`
		return prefix + strings.Repeat("a", length-len(prefix)-1) + `"`
	}
	tests := []struct {
		name       string
		expression string
		wantErr    string
	}{
		{"nesting at the limit", nested("(", maxNestingDepth), ""},
		{"nesting past the limit", nested("(", maxNestingDepth+1), "parentheses nest deeper"},
		{"not nesting past the limit", nested("not(", maxNestingDepth+1), "parentheses nest deeper"},
		{"parentheses inside a string", `Rider.name == "` + strings.Repeat("(", maxNestingDepth+1) + `"`, ""},
		{"length at the limit", stringOfLength(maxExpressionLength), ""},
		{"length past the limit", stringOfLength(maxExpressionLength + 1), "longer than"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compile(tt.expression)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, ErrSyntax) || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want ErrSyntax containing %q", err, tt.wantErr)
			}
		})
	}
}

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
			if _, err := compile(expression); err != nil {
				t.Fatalf("compile(%q): unexpected error: %v", expression, err)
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
			_, err := compile(tt.expression)
			if !errors.Is(err, ErrSyntax) || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("compile(%q) error = %v, want ErrSyntax containing %q", tt.expression, err, tt.wantErr)
			}
		})
	}
}
