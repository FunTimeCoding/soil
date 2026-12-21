package mock_socket

import "net/http"

func (s *Server) serve(
	w http.ResponseWriter,
	r *http.Request,
) {
	c, e := s.upgrader.Upgrade(w, r, nil)

	if e != nil {
		return
	}

	s.mutex.Lock()
	first := s.connection == nil
	s.connection = c
	s.mutex.Unlock()

	if first {
		close(s.connected)
	}

	for {
		if _, _, f := c.ReadMessage(); f != nil {
			return
		}
	}
}
