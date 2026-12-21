package mock_socket

import "github.com/funtimecoding/soil/pkg/assert"

func (s *Server) Close() {
	s.mutex.Lock()

	if s.connection != nil {
		assert.NoError(s.t, s.connection.Close())
		s.connection = nil
	}

	if s.client != nil {
		s.client.Close()
		s.client = nil
	}

	s.mutex.Unlock()
	s.server.Close()
}
