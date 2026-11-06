package rules

type node interface {
	evaluate(data map[string]any) (bool, error)
}

type orNode struct {
	operands []node
}

type andNode struct {
	operands []node
}

type notNode struct {
	operand node
}

type numberComparison struct {
	path     string
	operator string
	value    float64
}

type stringComparison struct {
	path  string
	value string
}

type booleanComparison struct {
	path  string
	value bool
}

type numberOneOf struct {
	path   string
	values []float64
	set    map[float64]struct{}
}

type stringOneOf struct {
	path   string
	values []string
	set    map[string]struct{}
}

type numberAllOf struct {
	path   string
	values []float64
}

type stringAllOf struct {
	path   string
	values []string
}
