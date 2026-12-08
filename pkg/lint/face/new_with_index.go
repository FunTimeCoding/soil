package face

import (
	"github.com/funtimecoding/soil/pkg/lint/fact"
	"github.com/funtimecoding/soil/pkg/source/index"
	"golang.org/x/tools/go/packages"
)

func NewWithIndex(
	snapshot *index.Snapshot,
	loaded []*packages.Package,
) *Set {
	result := New(loaded)
	externals := index.Externals[*[]*fact.Interface](snapshot, Kind())

	for _, interfaces := range externals {
		result.Add(*interfaces)
	}

	return result
}
