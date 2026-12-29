package upstream_server

import "net/http"

func (s *Server) Request(i int) *http.Request {
	s.t.Helper()
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if i >= len(s.requests) {
		s.t.Fatalf("request %d never reached %s", i, s.URL)
	}

	return s.requests[i]
}
