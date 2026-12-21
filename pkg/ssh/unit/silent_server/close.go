package silent_server

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Server) Close() {
	errors.LogReclose(s.listener)
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for _, c := range s.connections {
		errors.LogReclose(c)
	}
}
