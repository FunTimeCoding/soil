package silent_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
	"time"
)

func (s *Server) Reached() bool {
	s.t.Helper()
	assert.FatalOnError(
		s.t,
		s.listener.SetDeadline(time.Now().Add(100*time.Millisecond)),
	)
	c, e := s.listener.Accept()

	if e != nil {
		assert.ErrorIs(s.t, e, os.ErrDeadlineExceeded)

		return false
	}

	errors.LogClose(c)

	return true
}
