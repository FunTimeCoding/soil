package cookie_server

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"net"
	"net/url"
)

func (s *Server) HostLocator(
	host string,
	path string,
) string {
	l, e := url.Parse(s.server.URL)

	if e != nil {
		s.t.Fatalf("server address %q: %v", s.server.URL, e)
	}

	l.Host = net.JoinHostPort(host, l.Port())

	return join.Empty(l.String(), path)
}
