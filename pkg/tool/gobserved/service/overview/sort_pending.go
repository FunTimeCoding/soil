package overview

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/pending"
	"slices"
)

func sortPending(v []*pending.Pending) {
	slices.SortStableFunc(
		v,
		func(a, b *pending.Pending) int {
			return a.Fires.Compare(b.Fires)
		},
	)
}
