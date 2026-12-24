package face

import (
	"github.com/funtimecoding/soil/pkg/lint/fact"
	"github.com/funtimecoding/soil/pkg/source/index"
	"golang.org/x/tools/go/packages"
)

func FromSnapshot(
	snapshot *index.Snapshot,
	loaded []*packages.Package,
) *Set {
	result := New(loaded, WithIndex(snapshot))
	live := make(map[string]bool, len(loaded))

	for _, p := range loaded {
		live[p.PkgPath] = true
	}

	for path, interfaces := range index.Facts[*[]*fact.Interface](snapshot, Kind()) {
		if !live[path] {
			result.Add(*interfaces)
		}
	}

	return result
}
