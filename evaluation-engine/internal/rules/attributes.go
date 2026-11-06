package rules

type AttributeType string

const (
	AttributeNumber     AttributeType = "NUMBER"
	AttributeString     AttributeType = "STRING"
	AttributeBoolean    AttributeType = "BOOLEAN"
	AttributeNumberList AttributeType = "NUMBER_LIST"
	AttributeStringList AttributeType = "STRING_LIST"
)

type Attribute struct {
	Path   string
	Type   AttributeType
	Values []any
}

func (r *Expression) Attributes() []Attribute {
	return appendAttributes([]Attribute{}, r.root)
}

func appendAttributes(attributes []Attribute, n node) []Attribute {
	switch n := n.(type) {
	case orNode:
		for _, operand := range n.operands {
			attributes = appendAttributes(attributes, operand)
		}
	case andNode:
		for _, operand := range n.operands {
			attributes = appendAttributes(attributes, operand)
		}
	case notNode:
		attributes = appendAttributes(attributes, n.operand)
	case numberComparison:
		attributes = append(attributes, Attribute{Path: n.path, Type: AttributeNumber, Values: []any{n.value}})
	case stringComparison:
		attributes = append(attributes, Attribute{Path: n.path, Type: AttributeString, Values: []any{n.value}})
	case booleanComparison:
		attributes = append(attributes, Attribute{Path: n.path, Type: AttributeBoolean, Values: []any{n.value}})
	case numberOneOf:
		attributes = append(attributes, Attribute{Path: n.path, Type: AttributeNumber, Values: anyValues(n.values)})
	case stringOneOf:
		attributes = append(attributes, Attribute{Path: n.path, Type: AttributeString, Values: anyValues(n.values)})
	case numberAllOf:
		attributes = append(attributes, Attribute{Path: n.path, Type: AttributeNumberList, Values: anyValues(n.values)})
	case stringAllOf:
		attributes = append(attributes, Attribute{Path: n.path, Type: AttributeStringList, Values: anyValues(n.values)})
	}
	return attributes
}

func anyValues[T any](values []T) []any {
	result := make([]any, len(values))
	for i, value := range values {
		result[i] = value
	}
	return result
}
