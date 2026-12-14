package server

import (
	"authelia.com/provider/oauth2"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
)

func (s *Server) userDetail(
	w http.ResponseWriter,
	r *http.Request,
) {
	token := oauth2.AccessTokenFromRequest(r)

	if token == "" {
		challenge(w, http.StatusUnauthorized, "")

		return
	}

	v, e := s.service.UserDetail(r.Context(), token)

	switch {
	case e == nil:
		web.EncodeNotation(w, v)
	case forbidden.Is(e):
		challenge(w, http.StatusForbidden, constant.InsufficientScopeError)
	case tokenRefused(e):
		challenge(w, http.StatusUnauthorized, constant.InvalidTokenError)
	default:
		s.answer(r.Context(), w, e)
	}
}
