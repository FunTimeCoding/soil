package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
)

func (s *Server) passkeyRename(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.Panic(r.ParseForm())

	if e := s.service.RenamePasskey(
		r.Context(),
		guard.Subject(r),
		r.PathValue(constant.IdentifierParameter),
		r.FormValue(constant.PasskeyNameField),
	); e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	http.Redirect(w, r, constant.PasskeysPath, http.StatusFound)
}
