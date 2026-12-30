package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"net/http"
)

func (s *Server) createAuthoritySubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.Panic(r.ParseForm())
	b := &server.AuthorityBody{
		Name: r.PostFormValue(constant.NameParameter),
		Kind: server.AuthorityKind(
			r.PostFormValue(constant.KindParameter),
		),
		CommonName: r.PostFormValue(constant.CommonNameParameter),
	}
	optionalText(&b.Country, r.PostFormValue(constant.CountryParameter))
	optionalText(&b.Province, r.PostFormValue(constant.ProvinceParameter))
	optionalText(
		&b.Organization,
		r.PostFormValue(constant.OrganizationParameter),
	)
	optionalList(&b.PermittedDomain, r.PostFormValue(constant.DomainParameter))
	optionalList(
		&b.PermittedAddress,
		r.PostFormValue(constant.AddressParameter),
	)
	var kind *[]string
	optionalList(&kind, r.PostFormValue(constant.PermittedKindParameter))

	if kind != nil {
		b.PermittedKind = new(convert.TextLeafKind(*kind))
	}

	_, e := s.service.CreateAuthority(r.Context(), b)

	if e != nil {
		s.view.AnswerForm(
			w,
			r,
			s.reporter,
			e,
			constant.CreateAuthorityPath,
			r.PostForm,
		)

		return
	}

	http.Redirect(w, r, constant.AuthoritiesPath, http.StatusSeeOther)
}
