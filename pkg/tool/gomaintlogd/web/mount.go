package web

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
)

func (s *Server) Mount(g *guard.Mux) {
	s.view.Mount(g)
	g.OpenMount(route.Get(webConstant.LivePath), s.event())
	g.SessionOrOpen(route.Get(webConstant.RootPattern), s.dashboard)
	g.SessionOrOpen(route.Get(constant.EntriesPath), s.entries)
	g.SessionOrOpen(
		route.Get(
			fmt.Sprintf("%s/{%s}", constant.EntryPath, constant.Identifier),
		),
		s.entryPage,
	)
	g.SessionOrOpen(route.Get(constant.AddEntryPath), s.add)
	g.SessionOrOpen(route.Post(constant.AddEntryPath), s.addSubmit)
	g.SessionOrOpen(route.Get(constant.DetailPath), s.detail)
	g.SessionOrOpen(route.Get(constant.ClosePath), s.close)
	g.SessionOrOpen(route.Get(constant.EditPath), s.edit)
	g.SessionOrOpen(route.Post(constant.EditPath), s.editSubmit)
	g.SessionOrOpen(route.Post(constant.DeletePath), s.delete)
}
