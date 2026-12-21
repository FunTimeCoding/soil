package assistant_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"net/url"
)

func (s *Server) Host() string {
	u, e := url.Parse(s.server.URL)
	errors.Panic(e)

	return u.Host
}
