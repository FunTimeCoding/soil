package silent_server

import (
	"github.com/funtimecoding/soil/pkg/directory"
	"net"
)

func (s *Server) Client() *directory.Client {
	return directory.New("127.0.0.1", "dc=test").
		WithInsecure().
		WithPort(s.listener.Addr().(*net.TCPAddr).Port).
		WithCredential("cn=admin,dc=test", "secret")
}
