package web

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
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
		v, e := s.history.ByName(name)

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
	t, e := s.history.Top(constant.HistoryRuleCount, within)

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	v, f := s.history.Recent(within)

	if f != nil {
		s.view.Answer(w, q, s.reporter, f)

		return
	}

	s.view.RenderFragment(w, history_page.WindowView(t, v, chosen, now))
}
