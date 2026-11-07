grammar Rule;

root
    : or_expr EOF
    ;

or_expr
    : and_expr (OR and_expr)*
    ;

and_expr
    : unary_expr (AND unary_expr)*
    ;

unary_expr
    : NOT LPAREN or_expr RPAREN                                 # NotExpression
    | LPAREN or_expr RPAREN                                     # ParenthesizedExpression
    | IN SEGMENT STRING                                         # SegmentExpression
    | VARIABLE ( operator=(GT | LT | GTE | LTE) NUMBER
               | EQ literal=(NUMBER | STRING | BOOLEAN)
               | IN quantifier=(ONE | ALL) OF list )            # Comparison
    ;

list
    : LBRACKET ( numbers+=NUMBER (COMMA numbers+=NUMBER)*
               | strings+=STRING (COMMA strings+=STRING)* ) RBRACKET
    ;

LPAREN   : '(';
RPAREN   : ')';
LBRACKET : '[';
RBRACKET : ']';
COMMA    : ',';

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