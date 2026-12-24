package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web/component"
	"net/http"
)

func (s *Server) createRaid(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.Panic(r.ParseForm())
	identifier, e := s.service.CreateRaid(
		r.Context(),
		r.Form[constant.FileNameField],
	)

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	http.Redirect(w, r, component.RaidPath(identifier), http.StatusSeeOther)
}
