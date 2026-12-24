package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/lease_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/host_page"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) dashboard(
	w http.ResponseWriter,
	q *http.Request,
) {
	places, e := s.service.Hosts(q.Context())
	errors.Panic(e)
	unclaimed, f := s.service.Leases(
		q.Context(),
		lease_filter.New().Unclaimed(),
	)
	errors.Panic(f)
	s.view.RenderSummaryPage(
		w,
		constant.DashboardTitle,
		webConstant.RootPath,
		s.summaryItems(places, len(unclaimed)),
		host_page.Cards(places),
		html.H2(gomponents.Text(constant.UnclaimedHeading)),
		html.P(
			html.Small(
				html.A(
					html.Href(constant.LeasesPath),
					gomponents.Text(constant.AllLeasesLink),
				),
			),
		),
		component.LeaseTable(unclaimed, constant.NothingUnclaimed),
	)
}
