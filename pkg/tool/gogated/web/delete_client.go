package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"net/http"
)

func (s *Server) deleteClient(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.Panic(
		s.service.DeleteClient(
			r.Context(),
			r.PathValue(constant.IdentifierParameter),
		),
	)
	http.Redirect(w, r, constant.ClientsPath, http.StatusFound)
}
