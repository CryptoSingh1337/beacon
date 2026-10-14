grammar Rule;

root
    : or_expr EOF
    ;

or_expr
    : and_expr (OR and_expr)*                           # OrExpression
    ;

and_expr
    : unary_expr (AND unary_expr)*                      # AndExpression
    ;

unary_expr
    : NOT '(' or_expr ')'                               # NotExpression
    | '(' or_expr ')'                                   # ParenthesizedExpression
    | comparison                                        # ComparisonExpression
    ;

comparison
    : identifier (GT | LT | EQ | GTE | LTE) constant    # NumberComparison
    | identifier EQ string_literal                      # StringComparison
    ;

identifier
	: VARIABLE
	;

string_literal
    : STRING                                            # StringLiteral
    ;

constant
	: NUMBER
	;

AND : 'and';
OR  : 'or';
NOT : 'not';

GTE : '>=';
LTE : '<=';
EQ  : '==';
GT  : '>';
LT  : '<';

VARIABLE
    : [a-zA-Z] [a-zA-Z0-9]* ('.' [a-zA-Z] [a-zA-Z0-9]*)*
    ;

STRING
    : '"' ( '\\' . | ~["\\\r\n] )* '"'
    ;

NUMBER
    : '-'? [0-9]+ ('.' [0-9]+)?
    ;

WS
    : [ \t\r\n]+ -> skip
    ;