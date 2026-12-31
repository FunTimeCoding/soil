package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/web/authority_page"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/web/dashboard_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
	"slices"
)

func (s *Server) dashboard(
	w http.ResponseWriter,
	r *http.Request,
) {
	authority, e := s.service.Authorities(r.Context())
	errors.Panic(e)
	expiring, f := s.service.Expiring(r.Context())
	errors.Panic(f)
	summary := dashboard_page.Summary(len(authority), len(expiring))
	var publish gomponents.Node

	if s.service.Publishes() {
		pending, g := s.service.Pending(r.Context())
		errors.Panic(g)
		summary = slices.Insert(
			summary,
			1,
			dashboard_page.Pending(len(pending)),
		)
		publish = dashboard_page.Publish(pending)
	}

	s.view.RenderSummaryPage(
		w,
		constant.DashboardTitle,
		constant.DashboardPath,
		summary,
		html.H1(gomponents.Text(constant.DashboardTitle)),
		html.H2(gomponents.Text(constant.AuthoritiesTitle)),
		authority_page.Table(authority, s.service.Publishes()),
		publish,
	)
}
