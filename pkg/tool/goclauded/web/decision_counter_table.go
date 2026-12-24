package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/decision_counter_page"
	"maragu.dev/gomponents"
)

func (s *Server) decisionCounterTable(x context.Context) (gomponents.Node, error) {
	statistics, e := s.decisions.SessionStatistics(x)

	if e != nil {
		return nil, e
	}

	return decision_counter_page.Table(statistics), nil
}
