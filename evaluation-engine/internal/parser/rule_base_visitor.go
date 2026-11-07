// Code generated from Rule.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // Rule
import "github.com/antlr4-go/antlr/v4"

type BaseRuleVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseRuleVisitor) VisitRoot(ctx *RootContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitOr_expr(ctx *Or_exprContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitAnd_expr(ctx *And_exprContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitNotExpression(ctx *NotExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitParenthesizedExpression(ctx *ParenthesizedExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitSegmentExpression(ctx *SegmentExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitComparison(ctx *ComparisonContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitList(ctx *ListContext) interface{} {
	return v.VisitChildren(ctx)
}
