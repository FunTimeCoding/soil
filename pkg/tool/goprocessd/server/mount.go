package server

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func (s *Server) Mount(g *guard.Mux) {
	g.TokenMount(webConstant.InterfacePath, s.interfaceTree)
}
