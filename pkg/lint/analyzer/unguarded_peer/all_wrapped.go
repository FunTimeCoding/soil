package unguarded_peer

import "go/types"

func allWrapped(
	l []*Reference,
	wrapped map[types.Object]bool,
) bool {
	for _, r := range l {
		if !r.Guarded && !wrapped[r.Enclosing] {
			return false
		}
	}

	return len(l) > 0
}
