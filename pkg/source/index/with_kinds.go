package index

import "github.com/funtimecoding/soil/pkg/source/index/kind"

func WithKinds(kinds ...*kind.Kind) Option {
	return func(s *Snapshot) {
		s.kinds = kinds
	}
}
