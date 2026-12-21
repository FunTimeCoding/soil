package symbol

import (
	"go/types"
	"golang.org/x/tools/go/packages"
)

func packageIndex(groups ...[]*packages.Package) map[string]*types.Package {
	result := map[string]*types.Package{}

	for _, group := range groups {
		var queue []*types.Package

		for _, p := range group {
			if p.Types != nil {
				queue = append(queue, p.Types)
			}
		}

		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]

			if _, seen := result[p.Path()]; seen {
				continue
			}

			result[p.Path()] = p
			queue = append(queue, p.Imports()...)
		}
	}

	return result
}
