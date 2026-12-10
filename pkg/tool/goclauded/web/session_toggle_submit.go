package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/session_page"
	"github.com/funtimecoding/soil/pkg/web/form"
	"net/http"
)

func (s *Server) sessionToggleSubmit(
	w http.ResponseWriter,
	q *http.Request,
) {
	identifier := q.PathValue(constant.Identifier)
	refused := s.toggle(
		identifier,
		q.FormValue(constant.ToggleField),
		q.FormValue(constant.ToggleState) == constant.ToggleOn,
	)

	if s.view.IsExtendedRequest(q) {
		s.togglesFragment(w, q, identifier, refused)

		return
	}

	if refused != nil {
		form.IdentifierRedirect(
			w,
			q,
			session_page.Path(identifier),
			constant.ToggleAction,
			refused.Error(),
			nil,
		)

		return
	}

	http.Redirect(w, q, session_page.Path(identifier), http.StatusSeeOther)
}
