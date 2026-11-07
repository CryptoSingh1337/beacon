package parser_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/antlr4-go/antlr/v4"

	"github.com/CryptoSingh1337/beacon/evaluation-engine/internal/parser"
)

type errorCollector struct {
	*antlr.DefaultErrorListener
	errors []string
}

func newErrorCollector() *errorCollector {
	return &errorCollector{DefaultErrorListener: antlr.NewDefaultErrorListener()}
}

func (c *errorCollector) SyntaxError(_ antlr.Recognizer, _ any, line, column int, msg string, _ antlr.RecognitionException) {
	c.errors = append(c.errors, fmt.Sprintf("%d:%d %s", line, column, msg))
}

type errorKind int

const (
	none errorKind = iota
	// The lexer drops the bad characters and the parser still builds a
	// valid-looking tree, so callers that only check parser errors accept it.
	lexical
	syntactic
	lexicalAndSyntactic
)

func (k errorKind) String() string {
	return [...]string{"no", "lexical", "syntax", "lexical+syntax"}[k]
}

type parseResult struct {
	tree         parser.IRootContext
	lexerErrors  []string
	syntaxErrors []string
}

func (r parseResult) errorKind() errorKind {
	hasLexical, hasSyntax := len(r.lexerErrors) > 0, len(r.syntaxErrors) > 0
	switch {
	case hasLexical && hasSyntax:
		return lexicalAndSyntactic
	case hasLexical:
		return lexical
	case hasSyntax:
		return syntactic
	}
	return none
}

func (r parseResult) errorReport() string {
	var b strings.Builder
	for _, e := range r.lexerErrors {
		fmt.Fprintf(&b, "  lexer:  %s\n", e)
	}
	for _, e := range r.syntaxErrors {
		fmt.Fprintf(&b, "  parser: %s\n", e)
	}
	return b.String()
}

func parse(input string) parseResult {
	lexErrs, synErrs := newErrorCollector(), newErrorCollector()

	lexer := parser.NewRuleLexer(antlr.NewInputStream(input))
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(lexErrs)

	p := parser.NewRuleParser(antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel))
	p.RemoveErrorListeners()
	p.AddErrorListener(synErrs)

	tree := p.Root()
	return parseResult{tree: tree, lexerErrors: lexErrs.errors, syntaxErrors: synErrs.errors}
}

type token struct {
	name string
	text string
}

func lex(input string) ([]token, []string) {
	errs := newErrorCollector()
	lexer := parser.NewRuleLexer(antlr.NewInputStream(input))
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(errs)

	var tokens []token
	for tok := lexer.NextToken(); tok.GetTokenType() != antlr.TokenEOF; tok = lexer.NextToken() {
		name := lexer.SymbolicNames[tok.GetTokenType()]
		if name == "" {
			name = lexer.LiteralNames[tok.GetTokenType()]
		}
		tokens = append(tokens, token{name: name, text: tok.GetText()})
	}
	return tokens, errs.errors
}

// shape renders only the logical structure of a valid tree: groups are
// transparent, single-child and/or levels collapse, comparisons become [lhs op rhs].
func shape(root parser.IRootContext) string {
	return orShape(root.Or_expr())
}

// orTerms and andTerms unwrap the labeled alternatives; or_expr and and_expr
// each have a single alternative, so the assertion always holds on a valid tree.
func orTerms(ctx parser.IOr_exprContext) []parser.IAnd_exprContext {
	return ctx.(*parser.OrExpressionContext).AllAnd_expr()
}

func andTerms(ctx parser.IAnd_exprContext) []parser.IUnary_exprContext {
	return ctx.(*parser.AndExpressionContext).AllUnary_expr()
}

func orShape(ctx parser.IOr_exprContext) string {
	return group("or", orTerms(ctx), andShape)
}

func andShape(ctx parser.IAnd_exprContext) string {
	return group("and", andTerms(ctx), unaryShape)
}

func unaryShape(ctx parser.IUnary_exprContext) string {
	switch c := ctx.(type) {
	case *parser.NotExpressionContext:
		return "(not " + orShape(c.Or_expr()) + ")"
	case *parser.ParenthesizedExpressionContext:
		return orShape(c.Or_expr())
	case *parser.SegmentExpressionContext:
		return "[in " + c.SEGMENT().GetText() + " " + c.STRING().GetText() + "]"
	case *parser.ComparisonExpressionContext:
		return comparisonShape(c.Comparison())
	default:
		panic(fmt.Sprintf("unexpected unary_expr alternative %T", ctx))
	}
}

func comparisonShape(ctx parser.IComparisonContext) string {
	parts := make([]string, 0, ctx.GetChildCount())
	for _, child := range ctx.GetChildren() {
		parts = append(parts, child.(antlr.ParseTree).GetText())
	}
	return "[" + strings.Join(parts, " ") + "]"
}

func group[T any](op string, items []T, render func(T) string) string {
	if len(items) == 1 {
		return render(items[0])
	}
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = render(item)
	}
	return "(" + op + " " + strings.Join(parts, " ") + ")"
}

func repeatJoin(s, sep string, n int) string {
	return strings.Join(slices.Repeat([]string{s}, n), sep)
}

var validExpressions = []struct {
	name string
	expr string
}{
	{"comparison/greater than", `Rider.age > 20`},
	{"comparison/less than", `Rider.age < 60`},
	{"comparison/greater or equal", `Rider.age >= 18`},
	{"comparison/less or equal", `Rider.age <= 60`},
	{"comparison/equals number", `Rider.age == 30`},
	{"comparison/equals string", `Rider.city == "BANGALORE"`},
	{"comparison/equals true", `Rider.active == true`},
	{"comparison/equals false", `Rider.active == false`},

	{"number/decimal", `Rider.rating > 4.5`},
	{"number/zero", `Rider.age > 0`},
	{"number/zero decimal", `Rider.score >= 0.0`},
	{"number/leading zeros", `Rider.age > 007`},
	{"number/long fraction", `Order.amount < 3.14159265358979`},
	{"number/beyond int64", `Order.amount < 99999999999999999999999`},
	{"number/negative", `x > -20`},
	{"number/negative decimal", `x >= -0.5`},
	{"number/negative zero", `x == -0`},
	{"number/negative without spaces", `x>-20`},

	{"identifier/single segment", `age > 20`},
	{"identifier/single letter", `a > 1`},
	{"identifier/nested path", `Rider.address.city == "BANGALORE"`},
	{"identifier/deep path", `a.b.c.d.e.f.g > 1`},
	{"identifier/digits after first char", `Rider2.addr1.zip9 == "560001"`},
	{"identifier/mixed case", `rIdEr.AgE > 1`},
	{"identifier/keyword prefix", `android > 1 and order < 2 and nothing == "x"`},
	{"identifier/keyword prefix in later segments", `Rider.android > 1 and Rider.order.notes == "x"`},
	{"identifier/uppercase keywords", `AND > 1 and OR < 2 and NOT == "x"`},
	{"identifier/uppercase keyword segments", `Rider.AND > 1 and IN.value < 2 and Rider.Of == "x"`},
	{"identifier/in one of prefix", `index > 1 and oneself < 2 and offset == "x"`},
	{"identifier/uppercase in one of", `IN > 1 and ONE < 2 and OF == "x"`},
	{"identifier/boolean prefix", `trueish > 1 and falsey == "x"`},
	{"identifier/boolean prefix in later segments", `Rider.trueish > 1 and Rider.falsey.x == "x"`},
	{"identifier/capitalized booleans", `True > 1 and FALSE == "x"`},
	{"identifier/capitalized boolean segments", `Rider.True > 1 and FALSE.x == "x"`},

	{"string/empty", `x == ""`},
	{"string/whitespace only", `x == "   "`},
	{"string/escaped quote", `Rider.city == "Bangalore \"Central\""`},
	{"string/escaped backslash", `x == "C:\\temp"`},
	{"string/escaped backslash before closing quote", `x == "trailing\\"`},
	{"string/unknown escape", `x == "tab\there"`},
	{"string/literal tab", "x == \"a\tb\""},
	{"string/single quote inside", `x == "it's"`},
	{"string/keywords inside", `x == "a and b or not c"`},
	{"string/operators inside", `x == ">= <= == > < ( )"`},
	{"string/numeric content", `x == "20"`},
	{"string/boolean content", `x == "true"`},
	{"string/unicode", `Rider.city == "बेंगलुरु"`},
	{"string/emoji", `x == "🚀"`},

	{"in one of/numbers", `Rider.age in one of [18, 21, 30]`},
	{"in one of/single number", `x in one of [1]`},
	{"in one of/negative and decimal", `x in one of [-1, 2.5, 0]`},
	{"in one of/strings", `Rider.city in one of ["BLR", "DEL"]`},
	{"in one of/single string", `x in one of ["a"]`},
	{"in one of/escaped and empty strings", `x in one of ["a\"b", ""]`},
	{"in one of/no spaces in array", `x in one of [1,2,3]`},
	{"in one of/extra whitespace", "x in\none  of\t[ 1 ,\n 2 ]"},
	{"in one of/nested identifier", `Rider.address.city in one of ["BLR"]`},
	{"in one of/with logic", `Rider.age > 18 and Rider.city in one of ["BLR"] or not(x in one of [1])`},
	{"in one of/grouped", `(x in one of [1, 2])`},

	{"segment/alone", `in segment "beta-riders"`},
	{"segment/with logic", `in segment "a" and x > 1 or not(in segment "b")`},
	{"segment/keyword prefix", `segments == "gold" and Rider.segmentId > 1`},

	{"logical/and", `a > 1 and b < 2`},
	{"logical/or", `a > 1 or b < 2`},
	{"logical/and chain", `a > 1 and b < 2 and c == 3 and d >= 4`},
	{"logical/or chain", `a > 1 or b < 2 or c == 3 or d >= 4`},
	{"logical/mixed without parens", `a > 1 or b > 2 and c > 3`},
	{"logical/mixed with parens", `(Rider.age > 20 or Rider.age < 18) and Rider.active == true`},

	{"grouping/single", `(a > 1)`},
	{"grouping/redundant nesting", `((((a > 1))))`},
	{"grouping/both sides", `(a > 1 or b > 2) and (c > 3 or d > 4)`},
	{"grouping/nested", `(a > 1 and (b > 2 or (c > 3 and d > 4)))`},

	{"not/comparison", `not(Rider.gender == "MALE")`},
	{"not/space before paren", `not (a > 1)`},
	{"not/compound", `not(a > 1 and b < 2)`},
	{"not/double", `not(not(a > 1))`},
	{"not/triple", `not(not(not(a > 1)))`},
	{"not/grouped", `not((a > 1))`},
	{"not/both sides of and", `not(a > 1) and not(b > 2)`},
	{"not/mixed", `a > 1 and not(b > 2) or not(c == "x")`},

	{"whitespace/none", `Rider.age>20`},
	{"whitespace/none around groups", `(a>1)or(b<2)and not(c==3)`},
	{"whitespace/keyword after number", `a>1and b<2`},
	{"whitespace/keyword after string", `a == "x"or b < 2`},
	{"whitespace/none around booleans", `(a==true)or(b==false)`},
	{"whitespace/keyword after paren", `(a > 1)and(b < 2)`},
	{"whitespace/leading and trailing", "   a > 1   "},
	{"whitespace/tabs", "a\t>\t1\tand\tb\t<\t2"},
	{"whitespace/newlines", "a > 1\nand\nb < 2\n"},
	{"whitespace/crlf", "a > 1\r\nor b < 2\r\n"},
	{"whitespace/multiple spaces", "a    >    1     and     b  <  2"},
}

var invalidExpressions = []struct {
	name string
	expr string
	want errorKind
}{
	{"empty/empty input", ``, syntactic},
	{"empty/whitespace only", " \t\r\n ", syntactic},
	{"empty/empty parens", `()`, syntactic},
	{"empty/nested empty parens", `(())`, syntactic},

	{"incomplete/identifier only", `Rider.age`, syntactic},
	{"incomplete/number only", `20`, syntactic},
	{"incomplete/string only", `"BANGALORE"`, syntactic},
	{"incomplete/boolean only", `true`, syntactic},
	{"incomplete/missing right operand", `Rider.age >`, syntactic},
	{"incomplete/missing left operand", `> 20`, syntactic},
	{"incomplete/missing operator", `Rider.age 20`, syntactic},
	{"incomplete/operator only", `==`, syntactic},
	{"incomplete/and only", `and`, syntactic},
	{"incomplete/or only", `or`, syntactic},
	{"incomplete/not only", `not`, syntactic},

	{"operand/reversed", `20 < Rider.age`, syntactic},
	{"operand/number vs number", `1 > 2`, syntactic},
	{"operand/string vs string", `"a" == "a"`, syntactic},
	{"operand/string on left", `"BANGALORE" == Rider.city`, syntactic},
	{"operand/identifier vs identifier", `Rider.age > Driver.age`, syntactic},
	{"operand/bare word string", `Rider.city == BANGALORE`, syntactic},
	{"operand/string with greater than", `x > "a"`, syntactic},
	{"operand/string with less than", `x < "a"`, syntactic},
	{"operand/string with greater or equal", `x >= "a"`, syntactic},
	{"operand/string with less or equal", `x <= "a"`, syntactic},
	{"operand/boolean on left", `true == Rider.active`, syntactic},
	{"operand/boolean vs boolean", `true == false`, syntactic},
	{"operand/boolean with greater than", `x > true`, syntactic},
	{"operand/boolean with less or equal", `x <= false`, syntactic},
	{"operand/capitalized boolean", `x == True`, syntactic},
	{"operand/uppercase boolean", `x == FALSE`, syntactic},
	{"operand/parenthesized value", `x > (1)`, syntactic},
	{"operand/parenthesized identifier", `(x) > 1`, syntactic},
	{"operand/chained comparison", `x > 1 > 0`, syntactic},
	{"operand/chained equality", `x == "a" == "b"`, syntactic},
	{"operand/two values", `x > 1 2`, syntactic},

	{"operator/doubled", `x > > 1`, syntactic},
	{"operator/greater less", `x >< 1`, syntactic},
	{"operator/less greater", `x <> 1`, syntactic},
	{"operator/single equals", `x = 1`, lexicalAndSyntactic},
	{"operator/not equals", `x != 1`, lexicalAndSyntactic},
	{"operator/arrow", `x => 1`, lexicalAndSyntactic},
	{"operator/equals less", `x =< 1`, lexicalAndSyntactic},
	{"operator/unicode", `x ≥ 1`, lexicalAndSyntactic},
	{"operator/triple equals", `x === 1`, lexical},

	{"number/space after minus", `x > - 20`, lexical},
	{"number/double minus", `x > --20`, lexical},
	{"number/minus only", `x > -`, lexicalAndSyntactic},
	{"number/negative as second value", `x > 1 -2`, syntactic},
	{"number/explicit plus", `x > +20`, lexical},
	{"number/trailing dot", `x > 20.`, lexical},
	{"number/leading dot", `x > .5`, lexical},
	{"number/two dots", `x > 1.2.3`, lexicalAndSyntactic},
	{"number/scientific", `x > 1e5`, syntactic},
	{"number/hex", `x > 0x1F`, syntactic},
	{"number/underscore separator", `x > 1_000`, lexicalAndSyntactic},
	{"number/comma separator", `x > 1,000`, syntactic},
	{"number/space separator", `x > 1 000`, syntactic},

	{"identifier/leading digit", `1abc > 1`, syntactic},
	{"identifier/underscore", `rider_age > 1`, lexicalAndSyntactic},
	{"identifier/leading underscore", `_age > 1`, lexical},
	{"identifier/hyphen", `rider-age > 1`, lexicalAndSyntactic},
	{"identifier/trailing dot", `Rider. > 1`, lexical},
	{"identifier/leading dot", `.Rider > 1`, lexical},
	{"identifier/double dot", `Rider..age > 1`, lexicalAndSyntactic},
	{"identifier/segment starts with digit", `Rider.1st > 1`, lexicalAndSyntactic},
	{"identifier/index access", `Rider[0] > 1`, syntactic},
	{"identifier/dollar sign", `$x > 1`, lexical},
	{"identifier/non ascii", `नाम > 1`, lexicalAndSyntactic},
	{"identifier/keyword and", `and > 1`, syntactic},
	{"identifier/keyword or", `or == "x"`, syntactic},
	{"identifier/keyword not", `not > 1`, syntactic},
	{"identifier/keyword in", `in > 1`, syntactic},
	{"identifier/keyword one", `one == "x"`, syntactic},
	{"identifier/keyword of", `of < 2`, syntactic},
	{"identifier/keyword true", `true > 1`, syntactic},
	{"identifier/keyword false", `false == "x"`, syntactic},
	{"identifier/keyword segment", `segment == "x"`, syntactic},
	{"identifier/segment as last part", `Rider.segment > 1`, syntactic},
	{"identifier/segment as first part", `segment.tier < 2`, syntactic},
	{"identifier/keyword as first segment", `and.value > 1`, syntactic},
	{"identifier/keyword as middle segment", `Rider.not.value > 1`, syntactic},
	{"identifier/keyword as last segment", `Rider.or == "x"`, syntactic},
	{"identifier/in one of as segments", `Rider.in.one.of == "x"`, syntactic},
	{"identifier/all as segment", `Rider.all > 1`, syntactic},
	{"identifier/boolean as first segment", `true.value > 1`, syntactic},
	{"identifier/boolean as last segment", `Rider.false == "x"`, syntactic},
	{"identifier/keyword segment after and", `a > 1 and Rider.true == "x"`, syntactic},

	{"string/unterminated", `x == "abc`, lexicalAndSyntactic},
	{"string/closing quote escaped", `x == "abc\"`, lexicalAndSyntactic},
	{"string/single quoted", `x == 'abc'`, lexicalAndSyntactic},
	{"string/backtick quoted", "x == `abc`", lexicalAndSyntactic},
	{"string/raw newline inside", "x == \"a\nb\"", lexicalAndSyntactic},
	{"string/raw carriage return inside", "x == \"a\rb\"", lexicalAndSyntactic},
	{"string/adjacent literals", `x == "a" "b"`, syntactic},
	{"string/concatenation", `x == "a" + "b"`, lexicalAndSyntactic},

	{"in one of/empty array", `x in one of []`, syntactic},
	{"in one of/mixed number first", `x in one of [1, "a"]`, syntactic},
	{"in one of/mixed string first", `x in one of ["a", 1]`, syntactic},
	{"in one of/trailing comma", `x in one of [1,]`, syntactic},
	{"in one of/leading comma", `x in one of [,1]`, syntactic},
	{"in one of/missing comma", `x in one of [1 2]`, syntactic},
	{"in one of/unclosed", `x in one of [1, 2`, syntactic},
	{"in one of/unopened", `x in one of 1, 2]`, syntactic},
	{"in one of/no brackets", `x in one of 1`, syntactic},
	{"in one of/parens instead of brackets", `x in one of (1, 2)`, syntactic},
	{"in one of/identifier element", `x in one of [a, b]`, syntactic},
	{"in one of/nested array", `x in one of [[1]]`, syntactic},
	{"in one of/booleans", `x in one of [true, false]`, syntactic},
	{"in one of/mixed boolean", `x in one of ["a", true]`, syntactic},
	{"in one of/missing one", `x in of [1]`, syntactic},
	{"in one of/in only", `x in [1]`, syntactic},
	{"in one of/wrong order", `x one of in [1]`, syntactic},
	{"in one of/uppercase", `x IN ONE OF [1]`, syntactic},
	{"in one of/missing identifier", `in one of [1]`, syntactic},
	{"in one of/array on left", `[1] in one of x`, syntactic},
	{"in one of/chained comparison", `x in one of [1] > 0`, syntactic},
	{"in one of/semicolon separator", `x in one of [1; 2]`, lexicalAndSyntactic},

	{"segment/missing key", `in segment`, syntactic},
	{"segment/bare key", `in segment beta`, syntactic},
	{"segment/number key", `in segment 1`, syntactic},
	{"segment/compared", `in segment "x" == true`, syntactic},
	{"segment/with identifier", `x in segment "x"`, syntactic},
	{"segment/other word", `in other "x"`, syntactic},
	{"segment/path word", `in Rider.segment "x"`, syntactic},

	{"logical/trailing and", `a > 1 and`, syntactic},
	{"logical/leading and", `and a > 1`, syntactic},
	{"logical/trailing or", `a > 1 or`, syntactic},
	{"logical/leading or", `or a > 1`, syntactic},
	{"logical/double and", `a > 1 and and b < 2`, syntactic},
	{"logical/double or", `a > 1 or or b < 2`, syntactic},
	{"logical/and or", `a > 1 and or b < 2`, syntactic},
	{"logical/missing connector", `a > 1 b < 2`, syntactic},
	{"logical/adjacent groups", `(a > 1)(b < 2)`, syntactic},
	{"logical/uppercase AND", `a > 1 AND b < 2`, syntactic},
	{"logical/capitalized Or", `a > 1 Or b < 2`, syntactic},
	{"logical/keyword glued to identifier", `a > 1 andb < 2`, syntactic},
	{"logical/keyword glued to boolean", `a == trueand b < 2`, syntactic},
	{"logical/symbolic and", `a > 1 && b < 2`, lexicalAndSyntactic},
	{"logical/symbolic or", `a > 1 || b < 2`, lexicalAndSyntactic},
	{"logical/bang negation", `!(a > 1)`, lexical},

	{"not/without parens", `not a > 1`, syntactic},
	{"not/double without inner parens", `not not(a > 1)`, syntactic},
	{"not/empty", `not()`, syntactic},
	{"not/identifier only", `not(a)`, syntactic},
	{"not/unclosed", `not(a > 1`, syntactic},
	{"not/extra close", `not(a > 1))`, syntactic},
	{"not/capitalized", `Not(a > 1)`, syntactic},
	{"not/uppercase", `NOT(a > 1)`, syntactic},
	{"not/missing connector before", `a > 1 not(b > 2)`, syntactic},
	{"not/missing connector between", `not(a > 1) not(b > 2)`, syntactic},

	{"grouping/unclosed", `(a > 1`, syntactic},
	{"grouping/unopened", `a > 1)`, syntactic},
	{"grouping/extra close", `((a > 1)))`, syntactic},
	{"grouping/extra open", `(((a > 1))`, syntactic},
	{"grouping/empty group operand", `a > 1 and ()`, syntactic},
	{"grouping/trailing and inside", `(a > 1 and)`, syntactic},
	{"grouping/leading and inside", `(and a > 1)`, syntactic},
	{"grouping/reversed parens", `)a > 1(`, syntactic},
	{"grouping/square brackets", `[a > 1]`, syntactic},
	{"grouping/curly braces", `{a > 1}`, lexical},

	{"trailing/semicolon", `a > 1;`, lexical},
	{"trailing/hash comment", `a > 1 # comment`, lexicalAndSyntactic},
	{"trailing/slash comment", `a > 1 // comment`, lexicalAndSyntactic},
	{"trailing/identifier", `a > 1 b`, syntactic},

	{"control/nul byte", "a > 1\x00", lexical},
	{"control/byte order mark", "\uFEFFa > 1", lexical},
	{"control/non-breaking space", "a\u00A0> 1", lexical},
	{"control/zero-width space", "a >\u200B1", lexical},
	{"control/form feed", "a > 1\fand b < 2", lexical},
}

func TestParseValid(t *testing.T) {
	for _, tc := range validExpressions {
		t.Run(tc.name, func(t *testing.T) {
			r := parse(tc.expr)
			if got := r.errorKind(); got != none {
				t.Fatalf("expected %q to be valid, got %s errors:\n%s", tc.expr, got, r.errorReport())
			}
		})
	}
}

func TestParseInvalid(t *testing.T) {
	for _, tc := range invalidExpressions {
		t.Run(tc.name, func(t *testing.T) {
			r := parse(tc.expr)
			if got := r.errorKind(); got != tc.want {
				t.Fatalf("%q: want %s errors, got %s errors:\n%s", tc.expr, tc.want, got, r.errorReport())
			}
		})
	}
}

func TestParseTreeShape(t *testing.T) {
	tests := []struct {
		name string
		expr string
		want string
	}{
		{"single comparison", `a > 1`, `[a > 1]`},
		{"string comparison keeps quotes", `a == "x y"`, `[a == "x y"]`},
		{"boolean comparison", `a == true and b == false`, `(and [a == true] [b == false])`},
		{"and binds tighter than or", `a > 1 or b > 2 and c > 3`, `(or [a > 1] (and [b > 2] [c > 3]))`},
		{"and binds tighter than or on the left", `a > 1 and b > 2 or c > 3`, `(or (and [a > 1] [b > 2]) [c > 3])`},
		{"parens override precedence", `(a > 1 or b > 2) and c > 3`, `(and (or [a > 1] [b > 2]) [c > 3])`},
		{"and chain is flat", `a > 1 and b > 2 and c > 3`, `(and [a > 1] [b > 2] [c > 3])`},
		{"or chain is flat", `a > 1 or b > 2 or c > 3`, `(or [a > 1] [b > 2] [c > 3])`},
		{"redundant parens are transparent", `((a > 1))`, `[a > 1]`},
		{"grouped and inside and stays nested", `a > 1 and (b > 2 and c > 3)`, `(and [a > 1] (and [b > 2] [c > 3]))`},
		{"not applies to whole group", `not(a > 1 or b > 2) and c > 3`, `(and (not (or [a > 1] [b > 2])) [c > 3])`},
		{"not applies only to its group", `not(a > 1) or b > 2`, `(or (not [a > 1]) [b > 2])`},
		{"double not", `not(not(a > 1))`, `(not (not [a > 1]))`},
		{"whitespace does not change shape", "a>1\n\tor  b>2", `(or [a > 1] [b > 2])`},
		{"in one of is one comparison", `x in one of [1, 2]`, `[x in one of [1,2]]`},
		{"in one of inside and", `a > 1 and b in one of ["x", "y"]`, `(and [a > 1] [b in one of ["x","y"]])`},
		{"in one of inside not", `not(a in one of [1])`, `(not [a in one of [1]])`},
		{"segment reference", `in segment "x" and a > 1`, `(and [in segment "x"] [a > 1])`},
		{
			"realistic rule",
			`Rider.city == "BLR" and (Rider.age >= 18 and Rider.age <= 60) or not(Rider.blocked == true)`,
			`(or (and [Rider.city == "BLR"] (and [Rider.age >= 18] [Rider.age <= 60])) (not [Rider.blocked == true]))`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := parse(tc.expr)
			if r.errorKind() != none {
				t.Fatalf("%q failed to parse:\n%s", tc.expr, r.errorReport())
			}
			if got := shape(r.tree); got != tc.want {
				t.Fatalf("%q\n got: %s\nwant: %s", tc.expr, got, tc.want)
			}
		})
	}
}

func TestComparisonOperands(t *testing.T) {
	tests := []struct {
		expr      string
		wantIdent string
		wantOp    int
		wantValue string
		wantKind  string
	}{
		{`Rider.age > 20`, "Rider.age", parser.RuleParserGT, "20", "number"},
		{`Rider.age < 20`, "Rider.age", parser.RuleParserLT, "20", "number"},
		{`Rider.age >= 20.5`, "Rider.age", parser.RuleParserGTE, "20.5", "number"},
		{`Rider.age <= 0`, "Rider.age", parser.RuleParserLTE, "0", "number"},
		{`Rider.age == 30`, "Rider.age", parser.RuleParserEQ, "30", "number"},
		{`Rider.age > -20.5`, "Rider.age", parser.RuleParserGT, "-20.5", "number"},
		{`Rider.city == "BLR"`, "Rider.city", parser.RuleParserEQ, `"BLR"`, "string"},
		{`Rider.city == ""`, "Rider.city", parser.RuleParserEQ, `""`, "string"},
		{`Rider.city == "a\"b"`, "Rider.city", parser.RuleParserEQ, `"a\"b"`, "string"},
		{`Rider.city == "20"`, "Rider.city", parser.RuleParserEQ, `"20"`, "string"},
		{`Rider.active == "true"`, "Rider.active", parser.RuleParserEQ, `"true"`, "string"},
		{`Rider.active == true`, "Rider.active", parser.RuleParserEQ, "true", "boolean"},
		{`Rider.active == false`, "Rider.active", parser.RuleParserEQ, "false", "boolean"},
	}

	for _, tc := range tests {
		t.Run(tc.expr, func(t *testing.T) {
			r := parse(tc.expr)
			if r.errorKind() != none {
				t.Fatalf("%q failed to parse:\n%s", tc.expr, r.errorReport())
			}
			unary := andTerms(orTerms(r.tree.Or_expr())[0])[0]
			cmp := unary.(*parser.ComparisonExpressionContext).Comparison()

			if got := cmp.GetChild(1).(antlr.TerminalNode).GetSymbol().GetTokenType(); got != tc.wantOp {
				t.Errorf("operator token: got %d, want %d", got, tc.wantOp)
			}

			var kind, ident, value string
			switch c := cmp.(type) {
			case *parser.NumberComparisonContext:
				kind, ident, value = "number", c.VARIABLE().GetText(), c.NUMBER().GetText()
			case *parser.StringComparisonContext:
				kind, ident, value = "string", c.VARIABLE().GetText(), c.STRING().GetText()
			case *parser.BooleanComparisonContext:
				kind, ident, value = "boolean", c.VARIABLE().GetText(), c.BOOLEAN().GetText()
			default:
				t.Fatalf("unexpected comparison alternative %T", cmp)
			}

			if kind != tc.wantKind {
				t.Fatalf("expected a %s comparison, got a %s comparison", tc.wantKind, kind)
			}

			if ident != tc.wantIdent {
				t.Errorf("identifier: got %q, want %q", ident, tc.wantIdent)
			}
			if value != tc.wantValue {
				t.Errorf("value: got %q, want %q", value, tc.wantValue)
			}
		})
	}
}

func TestInOneOfOperands(t *testing.T) {
	tests := []struct {
		expr       string
		wantIdent  string
		wantValues []string
		wantString bool
	}{
		{`Rider.age in one of [18, 21]`, "Rider.age", []string{"18", "21"}, false},
		{`x in one of [-1.5]`, "x", []string{"-1.5"}, false},
		{`Rider.city in one of ["BLR", "DEL"]`, "Rider.city", []string{`"BLR"`, `"DEL"`}, true},
		{`x in one of ["a\"b", ""]`, "x", []string{`"a\"b"`, `""`}, true},
		{`x in one of ["20"]`, "x", []string{`"20"`}, true},
	}

	for _, tc := range tests {
		t.Run(tc.expr, func(t *testing.T) {
			r := parse(tc.expr)
			if r.errorKind() != none {
				t.Fatalf("%q failed to parse:\n%s", tc.expr, r.errorReport())
			}
			unary := andTerms(orTerms(r.tree.Or_expr())[0])[0]
			cmp, ok := unary.(*parser.ComparisonExpressionContext).Comparison().(*parser.InOneOfComparisonContext)
			if !ok {
				t.Fatalf("expected an in one of comparison, got %T", unary)
			}

			var tokens []antlr.Token
			switch a := cmp.Array_value().(type) {
			case *parser.StringArrayContext:
				if !tc.wantString {
					t.Fatalf("expected a number array, got a string array")
				}
				tokens = a.GetValues()
			case *parser.NumberArrayContext:
				if tc.wantString {
					t.Fatalf("expected a string array, got a number array")
				}
				tokens = a.GetValues()
			default:
				t.Fatalf("unexpected array alternative %T", a)
			}

			values := make([]string, len(tokens))
			for i, tok := range tokens {
				values[i] = tok.GetText()
			}
			if ident := cmp.VARIABLE().GetText(); ident != tc.wantIdent {
				t.Errorf("identifier: got %q, want %q", ident, tc.wantIdent)
			}
			if !slices.Equal(values, tc.wantValues) {
				t.Errorf("values: got %q, want %q", values, tc.wantValues)
			}
		})
	}
}

func TestLexerTokens(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"and vs identifiers", `and andy and.x Rider.and Rider.andy`, "AND VARIABLE RESERVED_VARIABLE RESERVED_VARIABLE VARIABLE"},
		{"or vs identifiers", `or order or.x`, "OR VARIABLE RESERVED_VARIABLE"},
		{"not vs identifiers", `not nothing not.x`, "NOT VARIABLE RESERVED_VARIABLE"},
		{"keyword in the middle of a path", `a.all.b`, "RESERVED_VARIABLE"},
		{"keywords are case sensitive", `AND Or nOT`, "VARIABLE VARIABLE VARIABLE"},
		{"operators", `>= <= == > <`, "GTE LTE EQ GT LT"},
		{"longest operator match", `>>=<`, "GT GTE LT"},
		{"keyword glued to number", `1and`, "NUMBER AND"},
		{"decimal is one token", `20.5`, "NUMBER"},
		{"negative number is one token", `-20.5`, "NUMBER"},
		{"operator before negative number", `>-1`, "GT NUMBER"},
		{"dotted path is one token", `a.b.c`, "VARIABLE"},
		{"escaped quote stays in string", `"a\"b"`, "STRING"},
		{"escaped backslash ends string", `"\\" x`, "STRING VARIABLE"},
		{"adjacent strings", `"a""b"`, "STRING STRING"},
		{"parens", `(not)`, "'(' NOT ')'"},
		{"in one of keywords", `in one of`, "IN ONE OF"},
		{"in one of vs identifiers", `inner oneway often in.x one.x of.x`, "VARIABLE VARIABLE VARIABLE RESERVED_VARIABLE RESERVED_VARIABLE RESERVED_VARIABLE"},
		{"in one of are case sensitive", `IN One oF`, "VARIABLE VARIABLE VARIABLE"},
		{"in segment keywords", `in segment "x"`, "IN SEGMENT STRING"},
		{"segment vs identifiers", `segments segment.x Rider.segment Rider.segments`, "VARIABLE RESERVED_VARIABLE RESERVED_VARIABLE VARIABLE"},
		{"array", `[1, "a"]`, "'[' NUMBER ',' STRING ']'"},
		{"booleans", `true false`, "BOOLEAN BOOLEAN"},
		{"booleans vs identifiers", `trueish falsey true.x Rider.false Rider.falsey`, "VARIABLE VARIABLE RESERVED_VARIABLE RESERVED_VARIABLE VARIABLE"},
		{"booleans are case sensitive", `True FALSE Rider.True`, "VARIABLE VARIABLE VARIABLE"},
		{"quoted boolean is a string", `"true"`, "STRING"},
		{"boolean glued to keyword", `trueand`, "VARIABLE"},
		{"whitespace is skipped", " \t\r\n", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokens, errs := lex(tc.input)
			if len(errs) > 0 {
				t.Fatalf("%q: unexpected lexer errors: %v", tc.input, errs)
			}
			names := make([]string, len(tokens))
			for i, tok := range tokens {
				names[i] = tok.name
			}
			if got := strings.Join(names, " "); got != tc.want {
				t.Fatalf("%q\n got: %s\nwant: %s", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseStress(t *testing.T) {
	const depth = 500
	const terms = 1000

	tests := []struct {
		name  string
		expr  string
		valid bool
	}{
		{"deeply nested parens", strings.Repeat("(", depth) + "a > 1" + strings.Repeat(")", depth), true},
		{"deeply nested not", strings.Repeat("not(", depth) + "a > 1" + strings.Repeat(")", depth), true},
		{"long and chain", repeatJoin("a > 1", " and ", terms), true},
		{"long or chain", repeatJoin("a > 1", " or ", terms), true},
		{"long alternating chain", repeatJoin("a > 1 and b == \"x\"", " or ", terms), true},
		{"long identifier path", repeatJoin("seg", ".", depth) + " > 1", true},
		{"long string literal", `x == "` + strings.Repeat("abc ", 10_000) + `"`, true},
		{"long number", "x > " + strings.Repeat("9", 1000) + "." + strings.Repeat("1", 1000), true},
		{"deeply nested parens missing one close", strings.Repeat("(", depth) + "a > 1" + strings.Repeat(")", depth-1), false},
		{"long chain with trailing and", repeatJoin("a > 1", " and ", terms) + " and", false},
		{"long chain with a bad term in the middle", repeatJoin("a > 1", " and ", terms/2) + " and a > " + repeatJoin("a > 1", " and ", terms/2), false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := parse(tc.expr)
			if valid := r.errorKind() == none; valid != tc.valid {
				t.Fatalf("want valid=%v, got valid=%v:\n%s", tc.valid, valid, r.errorReport())
			}
		})
	}

	t.Run("and chain keeps every term", func(t *testing.T) {
		r := parse(repeatJoin("a > 1", " and ", terms))
		if got := len(andTerms(orTerms(r.tree.Or_expr())[0])); got != terms {
			t.Fatalf("got %d terms, want %d", got, terms)
		}
	})
}

// FuzzParse checks that arbitrary input never panics and that a valid
// expression keeps its meaning when its tokens are re-spaced.
func FuzzParse(f *testing.F) {
	for _, tc := range validExpressions {
		f.Add(tc.expr)
	}
	for _, tc := range invalidExpressions {
		f.Add(tc.expr)
	}

	f.Fuzz(func(t *testing.T, expr string) {
		r := parse(expr)
		if r.errorKind() != none {
			return
		}

		tokens, _ := lex(expr)
		texts := make([]string, len(tokens))
		for i, tok := range tokens {
			texts[i] = tok.text
		}
		respaced := strings.Join(texts, " ")

		r2 := parse(respaced)
		if r2.errorKind() != none {
			t.Fatalf("%q is valid but re-spaced %q is not:\n%s", expr, respaced, r2.errorReport())
		}
		if got, want := shape(r2.tree), shape(r.tree); got != want {
			t.Fatalf("re-spacing changed shape of %q\n got: %s\nwant: %s", expr, got, want)
		}
	})
}
