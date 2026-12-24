package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/lease_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/lease_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) leases(
	w http.ResponseWriter,
	r *http.Request,
) {
	unclaimed := r.URL.Query().Get(constant.UnclaimedParameter) ==
		constant.UnclaimedValue
	f := lease_filter.New()

	if unclaimed {
		f.Unclaimed()
	}

	v, e := s.service.Leases(r.Context(), f)
	errors.Panic(e)
	s.view.RenderSummaryPage(
		w,
		constant.LeasesTitle,
		constant.LeasesPath,
		[]string{
			component.Counted(len(v), constant.LeaseWord, constant.LeasesWord),
		},
		html.H1(gomponents.Text(constant.LeasesTitle)),
		html.P(html.Small(lease_page.Toggle(unclaimed))),
		component.LeaseTable(v, constant.NothingUnclaimed),
	)
}
