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

// EnterOr_expr is called when production or_expr is entered.
func (s *BaseRuleListener) EnterOr_expr(ctx *Or_exprContext) {}

// ExitOr_expr is called when production or_expr is exited.
func (s *BaseRuleListener) ExitOr_expr(ctx *Or_exprContext) {}

// EnterAnd_expr is called when production and_expr is entered.
func (s *BaseRuleListener) EnterAnd_expr(ctx *And_exprContext) {}

// ExitAnd_expr is called when production and_expr is exited.
func (s *BaseRuleListener) ExitAnd_expr(ctx *And_exprContext) {}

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

// EnterComparison is called when production Comparison is entered.
func (s *BaseRuleListener) EnterComparison(ctx *ComparisonContext) {}

// ExitComparison is called when production Comparison is exited.
func (s *BaseRuleListener) ExitComparison(ctx *ComparisonContext) {}

// EnterList is called when production list is entered.
func (s *BaseRuleListener) EnterList(ctx *ListContext) {}

// ExitList is called when production list is exited.
func (s *BaseRuleListener) ExitList(ctx *ListContext) {}
