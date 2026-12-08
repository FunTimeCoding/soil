package usage

import "go/types"

func fieldTypes(n *types.Named) map[string]bool {
	result := map[string]bool{}
	s := n.Underlying().(*types.Struct)

	for field := range s.Fields() {
		if f := named(field.Type()); f != nil {
			result[qualified(f)] = true
		}
	}

	return result
}
