package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/web/client_page"
	"net/http"
	"net/url"
	"strings"
)

func (s *Server) createSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.Panic(r.ParseForm())
	name := strings.TrimSpace(r.FormValue(constant.DaemonField))
	rawLocators := r.FormValue(constant.LocatorsField)
	audiences := r.FormValue(constant.AudiencesField)
	scopes := r.FormValue(constant.ScopesField)
	var redirectLocators []string

	for line := range strings.SplitSeq(rawLocators, "\n") {
		trimmed := strings.TrimSpace(line)

		if trimmed != "" {
			redirectLocators = append(redirectLocators, trimmed)
		}
	}

	result, e := s.service.RegisterClient(
		r.Context(),
		register_client.NewFleetRequest(
			name,
			redirectLocators,
			strings.Fields(audiences),
			strings.Fields(scopes),
		),
	)

	if e != nil {
		preserve := url.Values{}
		preserve.Set(constant.DaemonField, name)
		preserve.Set(constant.LocatorsField, rawLocators)
		preserve.Set(constant.AudiencesField, audiences)
		preserve.Set(constant.ScopesField, scopes)
		s.view.AnswerForm(w, r, s.reporter, e, constant.CreatePath, preserve)

		return
	}

	s.view.RenderPage(
		w,
		"Client Created",
		constant.CreatePath,
		client_page.Created(result.ClientIdentifier, result.ClientSecret),
	)
}
