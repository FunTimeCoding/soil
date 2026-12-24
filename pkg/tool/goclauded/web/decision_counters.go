package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/decision_counter_page"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"github.com/funtimecoding/soil/pkg/web/subscription"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) decisionCounters(
	w http.ResponseWriter,
	q *http.Request,
) {
	table, e := s.decisionCounterTable(q.Context())

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	s.view.RenderLivePage(
		w,
		constant.DecisionCountersTitle,
		constant.DecisionCountersPath,
		subscription.Query(constant.DecisionCountersEvent),
		html.H3(gomponents.Text(constant.DecisionCountersTitle)),
		decision_counter_page.Note(),
		html.Div(extended.StreamSwap(constant.DecisionCountersEvent), table),
	)
}
