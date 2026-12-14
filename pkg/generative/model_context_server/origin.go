package model_context_server

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func (s *Server) origin(port int) *locator.Locator {
	result := locator.New(webConstant.Localhost).Port(port)

	if s.certificate == nil {
		result.Insecure()
	}

	return result
}
