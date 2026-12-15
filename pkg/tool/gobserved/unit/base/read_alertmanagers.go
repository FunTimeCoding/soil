package base

import "github.com/funtimecoding/soil/pkg/assert"

func (s *Server) ReadAlertmanagers() {
	s.t.Helper()
	assert.Count(s.t, 0, s.Daemon().Overview().Refresh(s.t.Context()))
}
