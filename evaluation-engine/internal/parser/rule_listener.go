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

	// EnterComparisonExpression is called when entering the ComparisonExpression production.
	EnterComparisonExpression(c *ComparisonExpressionContext)

	// EnterNumberComparison is called when entering the NumberComparison production.
	EnterNumberComparison(c *NumberComparisonContext)

	// EnterStringComparison is called when entering the StringComparison production.
	EnterStringComparison(c *StringComparisonContext)

	// EnterInOneOfComparison is called when entering the InOneOfComparison production.
	EnterInOneOfComparison(c *InOneOfComparisonContext)

	// EnterIdentifier is called when entering the identifier production.
	EnterIdentifier(c *IdentifierContext)

	// EnterString_literal is called when entering the string_literal production.
	EnterString_literal(c *String_literalContext)

	// EnterConstant is called when entering the constant production.
	EnterConstant(c *ConstantContext)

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

	// ExitComparisonExpression is called when exiting the ComparisonExpression production.
	ExitComparisonExpression(c *ComparisonExpressionContext)

	// ExitNumberComparison is called when exiting the NumberComparison production.
	ExitNumberComparison(c *NumberComparisonContext)

	// ExitStringComparison is called when exiting the StringComparison production.
	ExitStringComparison(c *StringComparisonContext)

	// ExitInOneOfComparison is called when exiting the InOneOfComparison production.
	ExitInOneOfComparison(c *InOneOfComparisonContext)

	// ExitIdentifier is called when exiting the identifier production.
	ExitIdentifier(c *IdentifierContext)

	// ExitString_literal is called when exiting the string_literal production.
	ExitString_literal(c *String_literalContext)

	// ExitConstant is called when exiting the constant production.
	ExitConstant(c *ConstantContext)

	// ExitNumberArray is called when exiting the NumberArray production.
	ExitNumberArray(c *NumberArrayContext)

	// ExitStringArray is called when exiting the StringArray production.
	ExitStringArray(c *StringArrayContext)
}
