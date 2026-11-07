package rules

func (r *Expression) Segments() []string {
	return appendSegments([]string{}, r.root)
}

func appendSegments(keys []string, n node) []string {
	switch n := n.(type) {
	case orNode:
		for _, operand := range n.operands {
			keys = appendSegments(keys, operand)
		}
	case andNode:
		for _, operand := range n.operands {
			keys = appendSegments(keys, operand)
		}
	case notNode:
		keys = appendSegments(keys, n.operand)
	case segmentNode:
		keys = append(keys, n.key)
	}
	return keys
}
