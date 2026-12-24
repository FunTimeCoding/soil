package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_filter"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/web/certificate_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) certificates(
	w http.ResponseWriter,
	r *http.Request,
) {
	result, e := s.service.Certificates(r.Context(), certificate_filter.New())
	errors.Panic(e)
	s.view.RenderPage(
		w,
		constant.CertificatesTitle,
		constant.CertificatesPath,
		html.H1(gomponents.Text(constant.CertificatesTitle)),
		html.P(
			html.A(
				html.Href(constant.IssueCertificatePath),
				gomponents.Text(constant.IssueCertificateTitle),
			),
		),
		certificate_page.Table(result),
	)
}
