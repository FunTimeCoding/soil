package server

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func (s *Server) MountLocal(g *guard.Mux) {
	g.OpenMount(webConstant.InterfacePath, s.interfaceTree)
}
