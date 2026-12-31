package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/web/authority_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) authorities(
	w http.ResponseWriter,
	r *http.Request,
) {
	result, e := s.service.Authorities(r.Context())
	errors.Panic(e)
	requests, f := s.service.AuthorityRequests(r.Context())
	errors.Panic(f)
	s.view.RenderPage(
		w,
		constant.AuthoritiesTitle,
		constant.AuthoritiesPath,
		html.H1(gomponents.Text(constant.AuthoritiesTitle)),
		html.P(
			html.A(
				html.Href(constant.CreateAuthorityPath),
				gomponents.Text(constant.CreateAuthorityTitle),
			),
		),
		authority_page.Table(result, s.service.Publishes()),
		authority_page.RequestTable(requests),
	)
}
