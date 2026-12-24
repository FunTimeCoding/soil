package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"net/http"
)

func (s *Server) deleteSession(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.Panic(
		s.service.DeleteAuthenticationSession(
			r.Context(),
			r.PathValue(constant.IdentifierParameter),
		),
	)
	http.Redirect(w, r, constant.SessionsPath, http.StatusFound)
}
