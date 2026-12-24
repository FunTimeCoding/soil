package ssh_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/ssh"
)

func (s *Server) Dial() *ssh.Client {
	s.t.Helper()
	result := ssh.New("alfa", "127.0.0.1", false, ssh.WithPassword(s.Password)).
		WithPort(s.Port)
	assert.NoError(s.t, result.Dial(s.t.Context()))
	s.t.Cleanup(result.Close)

	return result
}
