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
    | identifier IN ONE OF array_value                  # InOneOfComparison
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

array_value
    : '[' values+=NUMBER (',' values+=NUMBER)* ']'      # NumberArray
    | '[' values+=STRING (',' values+=STRING)* ']'      # StringArray
    ;

AND : 'and';
OR  : 'or';
NOT : 'not';

IN  : 'in';
ONE : 'one';
OF  : 'of';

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