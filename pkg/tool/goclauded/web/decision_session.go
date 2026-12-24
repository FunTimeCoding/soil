package web

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/decision_session_page"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"github.com/funtimecoding/soil/pkg/web/subscription"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
	"net/url"
)

func (s *Server) decisionSession(
	w http.ResponseWriter,
	q *http.Request,
) {
	name := q.URL.Query().Get(constant.SessionParameter)

	if name == "" {
		http.Redirect(w, q, constant.DecisionSessionsPath, http.StatusSeeOther)

		return
	}

	decisions, e := s.decisions.Decisions(q.Context(), name)

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	s.view.RenderLivePage(
		w,
		name,
		constant.DecisionSessionsPath,
		join.Empty(
			subscription.Query(constant.DecisionsEvent),
			"&",
			url.Values{constant.SessionParameter: {name}}.Encode(),
		),
		html.H3(gomponents.Text(name)),
		html.Div(
			extended.StreamSwap(constant.DecisionsEvent),
			decision_session_page.Grid(decisions),
		),
	)
}
