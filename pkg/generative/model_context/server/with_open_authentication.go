package server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"net/url"
)

func WithOpenAuthentication(
	resource string,
	issuer string,
) Option {
	return func(s *Server) {
		l, e := url.Parse(resource)
		errors.PanicOnError(e)
		s.openAuthentication = true
		s.resource = l
		s.issuer = issuer
	}
}
