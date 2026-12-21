package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
)

func (s *Server) Mount(g *guard.Mux) {
	g.TokenMount(webConstant.InterfacePath, s.interfaceTree)
	g.Token(route.Get(constant.StreamPath), s.stream())
}
