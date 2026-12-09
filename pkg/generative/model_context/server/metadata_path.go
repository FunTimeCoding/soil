package server

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func (s *Server) metadataPath() string {
	return join.Empty(webConstant.ProtectedResource, s.resource.Path)
}
