package caller_count

import (
	"cmp"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/result"
	"slices"
)

func Results(callers map[Key]int) []*result.Caller {
	entries := make([]*result.Caller, 0, len(callers))

	for k, count := range callers {
		entries = append(
			entries,
			result.NewCaller(k.Kind, k.PackagePath, k.Function, count),
		)
	}

	slices.SortFunc(
		entries,
		func(a, b *result.Caller) int {
			return cmp.Or(
				cmp.Compare(a.Kind, b.Kind),
				cmp.Compare(a.Package, b.Package),
				cmp.Compare(a.Function, b.Function),
			)
		},
	)

	return entries
}
