package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
)

func (s *Server) Mount(g *guard.Mux) {
	s.view.Mount(g)
	g.Open(route.Get(webConstant.RootPattern), s.whitelistPage)
	g.Open(route.Post(constant.KeepPath), s.keepSubmit)
	g.Open(route.Post(constant.ReleasePath), s.releaseSubmit)
	g.Open(route.Get(constant.CookiesPath), s.cookiePage)
	g.Open(route.Post(constant.CookieKeepPath), s.cookieKeepSubmit)
	g.OpenMount(route.Get(webConstant.LivePath), s.event())
}
