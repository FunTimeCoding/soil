package base

import (
	"github.com/funtimecoding/soil/pkg/system"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func (s *Server) Issuer() string {
	s.t.Helper()

	if s.listener == nil {
		s.port, s.listener = system.ClaimPort()
		s.t.Cleanup(s.release)
	}

	return locator.New(webConstant.Localhost).Insecure().Port(s.port).String()
}
