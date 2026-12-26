package face

import (
	"github.com/funtimecoding/soil/pkg/lint/fact"
	"github.com/funtimecoding/soil/pkg/source/index"
)

func WithWorkspace(snapshot *index.Snapshot) Option {
	return func(s *Set) {
		WithIndex(snapshot)(s)

		for path, interfaces := range index.Facts[*[]*fact.Interface](
			snapshot,
			Kind(),
		) {
			if !s.loaded[path] {
				s.Add(*interfaces)
			}
		}
	}
}
