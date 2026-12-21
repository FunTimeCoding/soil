package bidi_server

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Server) Drop() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.connection != nil {
		errors.Log(s.connection.CloseNow())
	}
}
