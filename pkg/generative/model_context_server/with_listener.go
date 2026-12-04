package model_context_server

import "net"

func WithListener(l net.Listener) Option {
	return func(s *Server) {
		s.listener = l
	}
}
