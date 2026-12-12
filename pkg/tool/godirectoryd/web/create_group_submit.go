package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/constant"
	"net/http"
	"net/url"
)

func (s *Server) createGroupSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	_, e := s.service.CreateGroup(r.Context(), r.FormValue(constant.NameField))

	if e != nil {
		s.view.AnswerIdentifiedForm(
			w,
			r,
			s.reporter,
			e,
			constant.GroupPath,
			constant.CreateGroupForm,
			url.Values{constant.NameField: {r.FormValue(constant.NameField)}},
		)

		return
	}

	http.Redirect(w, r, constant.GroupPath, http.StatusSeeOther)
}
