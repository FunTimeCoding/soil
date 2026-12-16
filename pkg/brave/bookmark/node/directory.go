package node

import "github.com/funtimecoding/soil/pkg/brave/constant"

func Directory(
	n *Node,
	name string,
) *Node {
	var result *Node
	ContainsFunction(
		n,
		func(o *Node) bool {
			if o.Type == constant.DirectoryType && o.Name == name {
				result = o

				return true
			}

			return false
		},
	)

	return result
}
