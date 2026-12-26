package change_sink

import "github.com/funtimecoding/soil/pkg/system"

func (s *Sink) encloses(paths ...string) bool {
	for _, path := range paths {
		if !system.Encloses(s.root, path) {
			s.dropped = append(s.dropped, path)

			return false
		}
	}

	return true
}
