package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/web/authority_page"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/web/dashboard_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) dashboard(
	w http.ResponseWriter,
	r *http.Request,
) {
	authority, e := s.service.Authorities(r.Context())
	errors.Panic(e)
	pending, f := s.service.Pending(r.Context())
	errors.Panic(f)
	expiring, g := s.service.Expiring(r.Context())
	errors.Panic(g)
	s.view.RenderSummaryPage(
		w,
		constant.DashboardTitle,
		constant.DashboardPath,
		dashboard_page.Summary(len(authority), len(pending), len(expiring)),
		html.H1(gomponents.Text(constant.DashboardTitle)),
		html.H2(gomponents.Text(constant.AuthoritiesTitle)),
		authority_page.Table(authority),
		dashboard_page.Publish(pending),
	)
}
