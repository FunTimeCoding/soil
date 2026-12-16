package node

func ContainsFunction(
	n *Node,
	f func(n *Node) bool,
) bool {
	for _, c := range n.Children {
		if f(c) {
			return true
		}

		if ContainsFunction(c, f) {
			return true
		}
	}

	return false
}
