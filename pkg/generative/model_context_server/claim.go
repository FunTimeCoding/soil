package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/system"
	"net"
)

func (s *Server) claim() (int, net.Listener) {
	if s.listener == nil {
		return system.ClaimPort()
	}

	return s.listener.Addr().(*net.TCPAddr).Port, s.listener
}
