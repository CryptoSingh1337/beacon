// Code generated from Rule.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // Rule
import "github.com/antlr4-go/antlr/v4"

type BaseRuleVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseRuleVisitor) VisitRoot(ctx *RootContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitOrExpression(ctx *OrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitAndExpression(ctx *AndExpressionContext) interface{} {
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

func (v *BaseRuleVisitor) VisitComparisonExpression(ctx *ComparisonExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitNumberComparison(ctx *NumberComparisonContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitStringComparison(ctx *StringComparisonContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitBooleanComparison(ctx *BooleanComparisonContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitInOneOfComparison(ctx *InOneOfComparisonContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitInAllOfComparison(ctx *InAllOfComparisonContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitNumberArray(ctx *NumberArrayContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseRuleVisitor) VisitStringArray(ctx *StringArrayContext) interface{} {
	return v.VisitChildren(ctx)
}
