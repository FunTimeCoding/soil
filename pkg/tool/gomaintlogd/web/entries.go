package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/web/entry_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
	"time"
)

func (s *Server) entries(
	w http.ResponseWriter,
	r *http.Request,
) {
	q := r.URL.Query()
	f := entry_filter.New()

	if v := q.Get(constant.System); v != "" {
		f.System(v)
	}

	if v := q.Get(constant.Service); v != "" {
		f.Service(v)
	}

	if v := q.Get(constant.Actor); v != "" {
		f.Actor(v)
	}

	if t, e := time.Parse(
		constant.FilterFormat,
		q.Get(constant.Start),
	); e == nil {
		f.Start(t)
	}

	if t, e := time.Parse(
		constant.FilterFormat,
		q.Get(constant.End),
	); e == nil {
		f.End(t)
	}

	entries, e := s.service.Entries(r.Context(), f)
	errors.Panic(e)
	table := entry_page.Table(entries)

	if s.view.IsExtendedRequest(r) {
		s.view.RenderFragment(w, table)

		return
	}

	s.view.RenderPage(
		w,
		constant.EntriesTitle,
		constant.EntriesPath,
		html.H1(gomponents.Text(constant.EntriesTitle)),
		entry_page.Filter(q),
		html.Div(html.ID(constant.EntriesMark), table),
	)
}
