package web

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
)

func (s *Server) Mount(g *guard.Mux) {
	s.view.Mount(g)
	g.SessionOrOpen(route.Get(webConstant.RootPattern), s.directory)
	g.SessionOrOpen(route.Get(constant.TargetPath), s.target)
}
