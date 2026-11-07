// Code generated from Rule.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // Rule
import "github.com/antlr4-go/antlr/v4"

// RuleListener is a complete listener for a parse tree produced by RuleParser.
type RuleListener interface {
	antlr.ParseTreeListener

	// EnterRoot is called when entering the root production.
	EnterRoot(c *RootContext)

	// EnterOrExpression is called when entering the OrExpression production.
	EnterOrExpression(c *OrExpressionContext)

	// EnterAndExpression is called when entering the AndExpression production.
	EnterAndExpression(c *AndExpressionContext)

	// EnterNotExpression is called when entering the NotExpression production.
	EnterNotExpression(c *NotExpressionContext)

	// EnterParenthesizedExpression is called when entering the ParenthesizedExpression production.
	EnterParenthesizedExpression(c *ParenthesizedExpressionContext)

	// EnterSegmentExpression is called when entering the SegmentExpression production.
	EnterSegmentExpression(c *SegmentExpressionContext)

	// EnterComparisonExpression is called when entering the ComparisonExpression production.
	EnterComparisonExpression(c *ComparisonExpressionContext)

	// EnterNumberComparison is called when entering the NumberComparison production.
	EnterNumberComparison(c *NumberComparisonContext)

	// EnterStringComparison is called when entering the StringComparison production.
	EnterStringComparison(c *StringComparisonContext)

	// EnterBooleanComparison is called when entering the BooleanComparison production.
	EnterBooleanComparison(c *BooleanComparisonContext)

	// EnterInOneOfComparison is called when entering the InOneOfComparison production.
	EnterInOneOfComparison(c *InOneOfComparisonContext)

	// EnterInAllOfComparison is called when entering the InAllOfComparison production.
	EnterInAllOfComparison(c *InAllOfComparisonContext)

	// EnterNumberArray is called when entering the NumberArray production.
	EnterNumberArray(c *NumberArrayContext)

	// EnterStringArray is called when entering the StringArray production.
	EnterStringArray(c *StringArrayContext)

	// ExitRoot is called when exiting the root production.
	ExitRoot(c *RootContext)

	// ExitOrExpression is called when exiting the OrExpression production.
	ExitOrExpression(c *OrExpressionContext)

	// ExitAndExpression is called when exiting the AndExpression production.
	ExitAndExpression(c *AndExpressionContext)

	// ExitNotExpression is called when exiting the NotExpression production.
	ExitNotExpression(c *NotExpressionContext)

	// ExitParenthesizedExpression is called when exiting the ParenthesizedExpression production.
	ExitParenthesizedExpression(c *ParenthesizedExpressionContext)

	// ExitSegmentExpression is called when exiting the SegmentExpression production.
	ExitSegmentExpression(c *SegmentExpressionContext)

	// ExitComparisonExpression is called when exiting the ComparisonExpression production.
	ExitComparisonExpression(c *ComparisonExpressionContext)

	// ExitNumberComparison is called when exiting the NumberComparison production.
	ExitNumberComparison(c *NumberComparisonContext)

	// ExitStringComparison is called when exiting the StringComparison production.
	ExitStringComparison(c *StringComparisonContext)

	// ExitBooleanComparison is called when exiting the BooleanComparison production.
	ExitBooleanComparison(c *BooleanComparisonContext)

	// ExitInOneOfComparison is called when exiting the InOneOfComparison production.
	ExitInOneOfComparison(c *InOneOfComparisonContext)

	// ExitInAllOfComparison is called when exiting the InAllOfComparison production.
	ExitInAllOfComparison(c *InAllOfComparisonContext)

	// ExitNumberArray is called when exiting the NumberArray production.
	ExitNumberArray(c *NumberArrayContext)

	// ExitStringArray is called when exiting the StringArray production.
	ExitStringArray(c *StringArrayContext)
}
