package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"github.com/funtimecoding/soil/pkg/web/subscription"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) decisionSessions(
	w http.ResponseWriter,
	q *http.Request,
) {
	list, e := s.decisionSessionList(q.Context())

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	s.view.RenderLivePage(
		w,
		constant.DecisionSessionsTitle,
		constant.DecisionSessionsPath,
		subscription.Query(constant.DecisionSessionsEvent),
		html.H3(gomponents.Text(constant.DecisionSessionsTitle)),
		html.P(
			html.A(
				html.Href(constant.DecisionCountersPath),
				gomponents.Text(constant.DecisionCountersTitle),
			),
		),
		html.Div(extended.StreamSwap(constant.DecisionSessionsEvent), list),
	)
}
