package server

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
)

func (s *Server) passkeyBegin(
	w http.ResponseWriter,
	r *http.Request,
) {
	cookie, e := r.Cookie(constant.CookieName)

	if e != nil {
		http.Error(w, "missing login session", http.StatusBadRequest)

		return
	}

	assertion, f := s.service.BeginPasskeyAuthentication(
		r.Context(),
		cookie.Value,
		passkeyMediation(r),
	)

	switch {
	case not_found.Is(f):
		http.Error(w, f.Error(), http.StatusBadRequest)

		return
	case f != nil:
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	web.EncodeNotation(w, assertion)
}
