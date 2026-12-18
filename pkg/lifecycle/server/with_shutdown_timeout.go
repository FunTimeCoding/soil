package server

import "time"

func (s *Server) WithShutdownTimeout(d time.Duration) *Server {
	s.shutdown = d

	return s
}
