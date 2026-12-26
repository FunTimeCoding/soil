package server

import "time"

func (s *Server) WithHeaderTimeout(d time.Duration) *Server {
	s.headerTimeout = d

	return s
}
