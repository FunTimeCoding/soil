package usage

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/named_type"
	"go/types"
)

func fieldTypes(n *types.Named) map[string]bool {
	result := map[string]bool{}
	s := n.Underlying().(*types.Struct)

	for field := range s.Fields() {
		if f := named_type.Named(field.Type()); f != nil {
			result[named_type.Qualified(f)] = true
		}
	}

	return result
}
