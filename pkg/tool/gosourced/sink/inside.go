package sink

import "github.com/funtimecoding/soil/pkg/system"

func (s *Sink) inside(paths ...string) bool {
	for _, path := range paths {
		if !system.InsideDirectory(s.root, path) {
			s.dropped = append(s.dropped, path)

			return false
		}
	}

	return true
}
