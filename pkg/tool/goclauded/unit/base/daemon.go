package base

import "github.com/funtimecoding/soil/pkg/tool/goclauded/daemon"

func (s *Server) Daemon() *daemon.Daemon {
	return s.daemon
}
