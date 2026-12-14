package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
)

func (s *Server) Mount(g *guard.Mux) {
	g.TokenMount(webConstant.InterfacePath, s.interfaceTree)
	g.OpenMount(constant.IngestPattern, s.interfaceTree)
}
