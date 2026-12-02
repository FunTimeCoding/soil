package web

import "github.com/funtimecoding/soil/pkg/web/guard"

func (s *Server) Mount(g *guard.Mux) {
	s.view.Mount(g)
	s.backup.Mount(g.Session)
}
