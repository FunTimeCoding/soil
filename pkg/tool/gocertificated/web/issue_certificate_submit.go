package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/web/certificate_page"
	"net/http"
)

func (s *Server) issueCertificateSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.Panic(r.ParseForm())
	b := &server.CertificateBody{
		Authority:  r.PostFormValue(constant.AuthorityParameter),
		Kind:       server.LeafKind(r.PostFormValue(constant.KindParameter)),
		CommonName: r.PostFormValue(constant.CommonNameParameter),
	}
	optionalList(&b.Host, r.PostFormValue(constant.HostParameter))
	optionalText(&b.Replaces, r.PostFormValue(constant.ReplacesParameter))
	var result *record.Record
	var key string
	e := optionalNumber(
		&b.ValidDay,
		r.PostFormValue(constant.ValidDayParameter),
	)

	if e == nil {
		result, key, e = s.service.IssueCertificate(r.Context(), b)
	}

	if e != nil {
		s.view.AnswerForm(
			w,
			r,
			s.reporter,
			e,
			constant.IssueCertificatePath,
			r.PostForm,
		)

		return
	}

	s.view.RenderPage(
		w,
		constant.IssueCertificateTitle,
		constant.IssueCertificatePath,
		certificate_page.Issued(result.Certificate, key),
	)
}
