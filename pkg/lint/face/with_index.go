package face

import (
	"github.com/funtimecoding/soil/pkg/lint/fact"
	"github.com/funtimecoding/soil/pkg/source/index"
)

func WithIndex(snapshot *index.Snapshot) Option {
	return func(s *Set) {
		externals := index.Externals[*[]*fact.Interface](snapshot, Kind())

		for _, interfaces := range externals {
			s.Add(*interfaces)
		}
	}
}
