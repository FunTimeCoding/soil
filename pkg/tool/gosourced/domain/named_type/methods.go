package named_type

import (
	"go/types"
	"slices"
	"strings"
)

func Methods(n *types.Named) []*types.Func {
	var result []*types.Func

	if i, okay := n.Underlying().(*types.Interface); okay {
		result = slices.Collect(i.ExplicitMethods())
	} else {
		result = slices.Collect(n.Methods())
	}

	slices.SortFunc(
		result,
		func(a, b *types.Func) int {
			return strings.Compare(
				strings.ToLower(a.Name()),
				strings.ToLower(b.Name()),
			)
		},
	)

	return result
}
