// Code generated from Rule.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // Rule
import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by RuleParser.
type RuleVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by RuleParser#root.
	VisitRoot(ctx *RootContext) interface{}

	// Visit a parse tree produced by RuleParser#OrExpression.
	VisitOrExpression(ctx *OrExpressionContext) interface{}

	// Visit a parse tree produced by RuleParser#AndExpression.
	VisitAndExpression(ctx *AndExpressionContext) interface{}

	// Visit a parse tree produced by RuleParser#NotExpression.
	VisitNotExpression(ctx *NotExpressionContext) interface{}

	// Visit a parse tree produced by RuleParser#ParenthesizedExpression.
	VisitParenthesizedExpression(ctx *ParenthesizedExpressionContext) interface{}

	// Visit a parse tree produced by RuleParser#SegmentExpression.
	VisitSegmentExpression(ctx *SegmentExpressionContext) interface{}

	// Visit a parse tree produced by RuleParser#ComparisonExpression.
	VisitComparisonExpression(ctx *ComparisonExpressionContext) interface{}

	// Visit a parse tree produced by RuleParser#NumberComparison.
	VisitNumberComparison(ctx *NumberComparisonContext) interface{}

	// Visit a parse tree produced by RuleParser#StringComparison.
	VisitStringComparison(ctx *StringComparisonContext) interface{}

	// Visit a parse tree produced by RuleParser#BooleanComparison.
	VisitBooleanComparison(ctx *BooleanComparisonContext) interface{}

	// Visit a parse tree produced by RuleParser#InOneOfComparison.
	VisitInOneOfComparison(ctx *InOneOfComparisonContext) interface{}

	// Visit a parse tree produced by RuleParser#InAllOfComparison.
	VisitInAllOfComparison(ctx *InAllOfComparisonContext) interface{}

	// Visit a parse tree produced by RuleParser#NumberArray.
	VisitNumberArray(ctx *NumberArrayContext) interface{}

	// Visit a parse tree produced by RuleParser#StringArray.
	VisitStringArray(ctx *StringArrayContext) interface{}
}
