package segment

import "go/types"

func childScopeContains(
	scope *types.Scope,
	name string,
) bool {
	for child := range scope.Children() {
		if child.Lookup(name) != nil {
			return true
		}

		if childScopeContains(child, name) {
			return true
		}
	}

	return false
}
