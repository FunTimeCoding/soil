package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/seed_page"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"github.com/funtimecoding/soil/pkg/web/subscription"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) seedsPage(
	w http.ResponseWriter,
	q *http.Request,
) {
	modified := q.URL.Query().Get(constant.SortParameter) ==
		constant.SortModified
	table, e := s.seedTable(q.Context(), modified)

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	event := constant.Seeds

	if modified {
		event = constant.SeedsRecent
	}

	s.view.RenderLivePage(
		w,
		constant.SeedsTitle,
		constant.SeedsPath,
		subscription.Query(event),
		html.H3(gomponents.Text(constant.SeedsTitle)),
		seed_page.Views(modified),
		html.Div(extended.StreamSwap(event), table),
		html.Script(html.Src(constant.SortableSource)),
		html.Script(gomponents.Raw(constant.SortableScript)),
	)
}
