package web

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/history_page"
	"net/http"
	"time"
)

func (s *Server) historyRegion(
	w http.ResponseWriter,
	q *http.Request,
) {
	values := q.URL.Query()
	chosen := history_page.WindowName(values.Get(constant.WindowParameter))
	now := time.Now()

	if name := values.Get(generativeConstant.ParameterName); name != "" {
		v, e := s.history.Records(q.Context(), record_query.New().Name(name))

		if e != nil {
			s.view.Answer(w, q, s.reporter, e)

			return
		}

		s.view.RenderFragment(
			w,
			history_page.RuleView(
				v,
				chosen,
				now.Add(-prometheusConstant.HistoryRetention),
				now,
			),
		)

		return
	}

	within := window.New(now.Add(-history_page.Span(chosen)), now)
	t, e := s.history.Top(q.Context(), constant.HistoryRuleCount, within)

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	v, f := s.history.Recent(q.Context(), within)

	if f != nil {
		s.view.Answer(w, q, s.reporter, f)

		return
	}

	s.view.RenderFragment(w, history_page.WindowView(t, v, chosen, now))
}
