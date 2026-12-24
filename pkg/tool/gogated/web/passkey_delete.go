package web

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
)

func (s *Server) passkeyDelete(
	w http.ResponseWriter,
	r *http.Request,
) {
	if e := s.service.DeletePasskey(
		r.Context(),
		guard.Subject(r),
		r.PathValue(constant.IdentifierParameter),
	); e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	http.Redirect(w, r, constant.PasskeysPath, http.StatusFound)
}
