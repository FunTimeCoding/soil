package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/decision_session_page"
	"maragu.dev/gomponents"
)

func (s *Server) decisionSessionList(x context.Context) (gomponents.Node, error) {
	sessions, e := s.decisions.Sessions(x)

	if e != nil {
		return nil, e
	}

	return decision_session_page.List(sessions), nil
}
