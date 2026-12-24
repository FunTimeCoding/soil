package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/session_page"
	"maragu.dev/gomponents"
)

func (s *Server) rosterSection(x context.Context) (gomponents.Node, error) {
	cards, e := s.rosterCards(x)

	if e != nil {
		return nil, e
	}

	return session_page.Roster(cards), nil
}
