package web

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/session_page"
	"net/http"
)

func (s *Server) sessionToggleSubmit(
	w http.ResponseWriter,
	q *http.Request,
) {
	identifier := q.PathValue(constant.Identifier)
	refused := s.toggle(
		q.Context(),
		identifier,
		q.FormValue(constant.ToggleField),
		q.FormValue(constant.ToggleState) == constant.ToggleChecked,
	)

	if s.view.IsExtendedRequest(q) {
		if refused != nil && classify.Reportable(refused) {
			s.view.Answer(w, q, s.reporter, refused)

			return
		}

		s.togglesFragment(w, q, identifier, refused)

		return
	}

	if refused != nil {
		s.view.AnswerIdentifiedForm(
			w,
			q,
			s.reporter,
			refused,
			session_page.Path(identifier),
			constant.ToggleAction,
			nil,
		)

		return
	}

	http.Redirect(w, q, session_page.Path(identifier), http.StatusSeeOther)
}
