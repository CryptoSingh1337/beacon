// Code generated from Rule.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // Rule
import "github.com/antlr4-go/antlr/v4"

// BaseRuleListener is a complete listener for a parse tree produced by RuleParser.
type BaseRuleListener struct{}

var _ RuleListener = &BaseRuleListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseRuleListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseRuleListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseRuleListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseRuleListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterRoot is called when production root is entered.
func (s *BaseRuleListener) EnterRoot(ctx *RootContext) {}

// ExitRoot is called when production root is exited.
func (s *BaseRuleListener) ExitRoot(ctx *RootContext) {}

// EnterOrExpression is called when production OrExpression is entered.
func (s *BaseRuleListener) EnterOrExpression(ctx *OrExpressionContext) {}

// ExitOrExpression is called when production OrExpression is exited.
func (s *BaseRuleListener) ExitOrExpression(ctx *OrExpressionContext) {}

// EnterAndExpression is called when production AndExpression is entered.
func (s *BaseRuleListener) EnterAndExpression(ctx *AndExpressionContext) {}

// ExitAndExpression is called when production AndExpression is exited.
func (s *BaseRuleListener) ExitAndExpression(ctx *AndExpressionContext) {}

// EnterNotExpression is called when production NotExpression is entered.
func (s *BaseRuleListener) EnterNotExpression(ctx *NotExpressionContext) {}

// ExitNotExpression is called when production NotExpression is exited.
func (s *BaseRuleListener) ExitNotExpression(ctx *NotExpressionContext) {}

// EnterParenthesizedExpression is called when production ParenthesizedExpression is entered.
func (s *BaseRuleListener) EnterParenthesizedExpression(ctx *ParenthesizedExpressionContext) {}

// ExitParenthesizedExpression is called when production ParenthesizedExpression is exited.
func (s *BaseRuleListener) ExitParenthesizedExpression(ctx *ParenthesizedExpressionContext) {}

// EnterSegmentExpression is called when production SegmentExpression is entered.
func (s *BaseRuleListener) EnterSegmentExpression(ctx *SegmentExpressionContext) {}

// ExitSegmentExpression is called when production SegmentExpression is exited.
func (s *BaseRuleListener) ExitSegmentExpression(ctx *SegmentExpressionContext) {}

// EnterComparisonExpression is called when production ComparisonExpression is entered.
func (s *BaseRuleListener) EnterComparisonExpression(ctx *ComparisonExpressionContext) {}

// ExitComparisonExpression is called when production ComparisonExpression is exited.
func (s *BaseRuleListener) ExitComparisonExpression(ctx *ComparisonExpressionContext) {}

// EnterNumberComparison is called when production NumberComparison is entered.
func (s *BaseRuleListener) EnterNumberComparison(ctx *NumberComparisonContext) {}

// ExitNumberComparison is called when production NumberComparison is exited.
func (s *BaseRuleListener) ExitNumberComparison(ctx *NumberComparisonContext) {}

// EnterStringComparison is called when production StringComparison is entered.
func (s *BaseRuleListener) EnterStringComparison(ctx *StringComparisonContext) {}

// ExitStringComparison is called when production StringComparison is exited.
func (s *BaseRuleListener) ExitStringComparison(ctx *StringComparisonContext) {}

// EnterBooleanComparison is called when production BooleanComparison is entered.
func (s *BaseRuleListener) EnterBooleanComparison(ctx *BooleanComparisonContext) {}

// ExitBooleanComparison is called when production BooleanComparison is exited.
func (s *BaseRuleListener) ExitBooleanComparison(ctx *BooleanComparisonContext) {}

// EnterInOneOfComparison is called when production InOneOfComparison is entered.
func (s *BaseRuleListener) EnterInOneOfComparison(ctx *InOneOfComparisonContext) {}

// ExitInOneOfComparison is called when production InOneOfComparison is exited.
func (s *BaseRuleListener) ExitInOneOfComparison(ctx *InOneOfComparisonContext) {}

// EnterInAllOfComparison is called when production InAllOfComparison is entered.
func (s *BaseRuleListener) EnterInAllOfComparison(ctx *InAllOfComparisonContext) {}

// ExitInAllOfComparison is called when production InAllOfComparison is exited.
func (s *BaseRuleListener) ExitInAllOfComparison(ctx *InAllOfComparisonContext) {}

// EnterNumberArray is called when production NumberArray is entered.
func (s *BaseRuleListener) EnterNumberArray(ctx *NumberArrayContext) {}

// ExitNumberArray is called when production NumberArray is exited.
func (s *BaseRuleListener) ExitNumberArray(ctx *NumberArrayContext) {}

// EnterStringArray is called when production StringArray is entered.
func (s *BaseRuleListener) EnterStringArray(ctx *StringArrayContext) {}

// ExitStringArray is called when production StringArray is exited.
func (s *BaseRuleListener) ExitStringArray(ctx *StringArrayContext) {}
