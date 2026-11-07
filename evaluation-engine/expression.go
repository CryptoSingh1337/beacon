package evalengine

type expression struct {
	root     node
	segments []string
}

var everyone = &expression{segments: []string{}}

func (e *expression) evaluate(data map[string]any, segments segmentSet) (bool, error) {
	if e.root == nil {
		return true, nil
	}
	if err := segments.check(e.segments); err != nil {
		return false, err
	}
	return e.root.evaluate(scope{data: data, segments: segments})
}

func (e *expression) attributes() []Attribute {
	attributes := []Attribute{}
	walk(e.root, func(n node) {
		if comparison, ok := n.(comparison); ok {
			attributes = append(attributes, comparison.attribute())
		}
	})
	return attributes
}

func segmentKeys(root node) []string {
	keys := []string{}
	walk(root, func(n node) {
		if segment, ok := n.(segmentNode); ok {
			keys = append(keys, segment.key)
		}
	})
	return keys
}

func walk(n node, visit func(node)) {
	visit(n)
	switch n := n.(type) {
	case orNode:
		for _, operand := range n.operands {
			walk(operand, visit)
		}
	case andNode:
		for _, operand := range n.operands {
			walk(operand, visit)
		}
	case notNode:
		walk(n.operand, visit)
	}
}

type node interface {
	evaluate(in scope) (bool, error)
}

type comparison interface {
	node
	attribute() Attribute
}

type scope struct {
	data     map[string]any
	segments segmentSet
}

type orNode struct {
	operands []node
}

func (n orNode) evaluate(in scope) (bool, error) {
	for _, operand := range n.operands {
		value, err := operand.evaluate(in)
		if err != nil {
			return false, err
		}
		if value {
			return true, nil
		}
	}
	return false, nil
}

type andNode struct {
	operands []node
}

func (n andNode) evaluate(in scope) (bool, error) {
	for _, operand := range n.operands {
		value, err := operand.evaluate(in)
		if err != nil || !value {
			return false, err
		}
	}
	return true, nil
}

type notNode struct {
	operand node
}

func (n notNode) evaluate(in scope) (bool, error) {
	value, err := n.operand.evaluate(in)
	if err != nil {
		return false, err
	}
	return !value, nil
}

type segmentNode struct {
	key string
}

func (n segmentNode) evaluate(in scope) (bool, error) {
	return in.segments.evaluate(n.key, in.data)
}

type numberComparison struct {
	path     string
	operator string
	value    float64
}

func (n numberComparison) evaluate(in scope) (bool, error) {
	actual, err := numberAt(in.data, n.path)
	if err != nil {
		return false, err
	}
	switch n.operator {
	case ">":
		return actual > n.value, nil
	case "<":
		return actual < n.value, nil
	case ">=":
		return actual >= n.value, nil
	case "<=":
		return actual <= n.value, nil
	}
	return actual == n.value, nil
}

func (n numberComparison) attribute() Attribute {
	return Attribute{Path: n.path, Type: AttributeNumber, Values: []any{n.value}}
}

type stringComparison struct {
	path  string
	value string
}

func (n stringComparison) evaluate(in scope) (bool, error) {
	actual, err := stringAt(in.data, n.path)
	if err != nil {
		return false, err
	}
	return actual == n.value, nil
}

func (n stringComparison) attribute() Attribute {
	return Attribute{Path: n.path, Type: AttributeString, Values: []any{n.value}}
}

type booleanComparison struct {
	path  string
	value bool
}

func (n booleanComparison) evaluate(in scope) (bool, error) {
	actual, err := booleanAt(in.data, n.path)
	if err != nil {
		return false, err
	}
	return actual == n.value, nil
}

func (n booleanComparison) attribute() Attribute {
	return Attribute{Path: n.path, Type: AttributeBoolean, Values: []any{n.value}}
}

type numberOneOf struct {
	path   string
	values []float64
	set    map[float64]struct{}
}

func (n numberOneOf) evaluate(in scope) (bool, error) {
	actual, err := numberAt(in.data, n.path)
	if err != nil {
		return false, err
	}
	_, found := n.set[actual]
	return found, nil
}

func (n numberOneOf) attribute() Attribute {
	return Attribute{Path: n.path, Type: AttributeNumber, Values: anyValues(n.values)}
}

type stringOneOf struct {
	path   string
	values []string
	set    map[string]struct{}
}

func (n stringOneOf) evaluate(in scope) (bool, error) {
	actual, err := stringAt(in.data, n.path)
	if err != nil {
		return false, err
	}
	_, found := n.set[actual]
	return found, nil
}

func (n stringOneOf) attribute() Attribute {
	return Attribute{Path: n.path, Type: AttributeString, Values: anyValues(n.values)}
}

type numberAllOf struct {
	path   string
	values []float64
}

func (n numberAllOf) evaluate(in scope) (bool, error) {
	actual, err := numbersAt(in.data, n.path)
	if err != nil {
		return false, err
	}
	return containsAll(actual, n.values), nil
}

func (n numberAllOf) attribute() Attribute {
	return Attribute{Path: n.path, Type: AttributeNumberList, Values: anyValues(n.values)}
}

type stringAllOf struct {
	path   string
	values []string
}

func (n stringAllOf) evaluate(in scope) (bool, error) {
	actual, err := stringsAt(in.data, n.path)
	if err != nil {
		return false, err
	}
	return containsAll(actual, n.values), nil
}

func (n stringAllOf) attribute() Attribute {
	return Attribute{Path: n.path, Type: AttributeStringList, Values: anyValues(n.values)}
}
