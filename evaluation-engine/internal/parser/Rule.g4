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
    | IN SEGMENT STRING                                 # SegmentExpression
    | comparison                                        # ComparisonExpression
    ;

comparison
    : VARIABLE (GT | LT | EQ | GTE | LTE) NUMBER        # NumberComparison
    | VARIABLE EQ STRING                                # StringComparison
    | VARIABLE EQ BOOLEAN                               # BooleanComparison
    | VARIABLE IN ONE OF array_value                    # InOneOfComparison
    | VARIABLE IN ALL OF array_value                    # InAllOfComparison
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
ALL : 'all';
OF  : 'of';

SEGMENT : 'segment';

GTE : '>=';
LTE : '<=';
EQ  : '==';
GT  : '>';
LT  : '<';

BOOLEAN
    : 'true'
    | 'false'
    ;

RESERVED_VARIABLE
    : (PART '.')* RESERVED_WORD ('.' PART)*
    ;

VARIABLE
    : PART ('.' PART)*
    ;

fragment PART
    : [a-zA-Z] [a-zA-Z0-9]*
    ;

fragment RESERVED_WORD
    : AND
    | OR
    | NOT
    | IN
    | ONE
    | ALL
    | OF
    | SEGMENT
    | BOOLEAN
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