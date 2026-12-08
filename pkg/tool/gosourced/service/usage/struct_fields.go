package usage

import "go/types"

func structFields(n *types.Named) []string {
	s := n.Underlying().(*types.Struct)
	result := make([]string, 0, s.NumFields())

	for field := range s.Fields() {
		result = append(result, field.Name())
	}

	return result
}
