package rules

import (
	"strconv"

	"github.com/antlr4-go/antlr/v4"

	ruleparser "github.com/CryptoSingh1337/beacon/evaluation-engine/internal/parser"
)

type AttributeType string

const (
	AttributeNumber     AttributeType = "NUMBER"
	AttributeString     AttributeType = "STRING"
	AttributeBoolean    AttributeType = "BOOLEAN"
	AttributeNumberList AttributeType = "NUMBER_LIST"
	AttributeStringList AttributeType = "STRING_LIST"
)

type Attribute struct {
	Path   string
	Type   AttributeType
	Values []any
}

type attributeCollector struct {
	*ruleparser.BaseRuleListener
	attributes []Attribute
}

func (r *Expression) Attributes() []Attribute {
	collector := &attributeCollector{BaseRuleListener: &ruleparser.BaseRuleListener{}, attributes: []Attribute{}}
	antlr.ParseTreeWalkerDefault.Walk(collector, r.tree)
	return collector.attributes
}

func (c *attributeCollector) EnterNumberComparison(ctx *ruleparser.NumberComparisonContext) {
	c.add(ctx.VARIABLE().GetText(), AttributeNumber, numberValues([]antlr.Token{ctx.NUMBER().GetSymbol()}))
}

func (c *attributeCollector) EnterStringComparison(ctx *ruleparser.StringComparisonContext) {
	c.add(ctx.VARIABLE().GetText(), AttributeString, stringValues([]antlr.Token{ctx.STRING().GetSymbol()}))
}

func (c *attributeCollector) EnterBooleanComparison(ctx *ruleparser.BooleanComparisonContext) {
	c.add(ctx.VARIABLE().GetText(), AttributeBoolean, []any{ctx.BOOLEAN().GetText() == "true"})
}

func (c *attributeCollector) EnterInOneOfComparison(ctx *ruleparser.InOneOfComparisonContext) {
	switch array := ctx.Array_value().(type) {
	case *ruleparser.NumberArrayContext:
		c.add(ctx.VARIABLE().GetText(), AttributeNumber, numberValues(array.GetValues()))
	case *ruleparser.StringArrayContext:
		c.add(ctx.VARIABLE().GetText(), AttributeString, stringValues(array.GetValues()))
	}
}

func (c *attributeCollector) EnterInAllOfComparison(ctx *ruleparser.InAllOfComparisonContext) {
	switch array := ctx.Array_value().(type) {
	case *ruleparser.NumberArrayContext:
		c.add(ctx.VARIABLE().GetText(), AttributeNumberList, numberValues(array.GetValues()))
	case *ruleparser.StringArrayContext:
		c.add(ctx.VARIABLE().GetText(), AttributeStringList, stringValues(array.GetValues()))
	}
}

func (c *attributeCollector) add(path string, attributeType AttributeType, values []any) {
	c.attributes = append(c.attributes, Attribute{Path: path, Type: attributeType, Values: values})
}

func numberValues(tokens []antlr.Token) []any {
	values := make([]any, 0, len(tokens))
	for _, token := range tokens {
		if n, err := strconv.ParseFloat(token.GetText(), 64); err == nil {
			values = append(values, n)
		}
	}
	return values
}

func stringValues(tokens []antlr.Token) []any {
	values := make([]any, 0, len(tokens))
	for _, token := range tokens {
		if s, err := strconv.Unquote(token.GetText()); err == nil {
			values = append(values, s)
		}
	}
	return values
}
