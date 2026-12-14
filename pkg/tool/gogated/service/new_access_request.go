package service

import (
	"authelia.com/provider/oauth2"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
	"net/http"
)

func (s *Service) NewAccessRequest(
	r *http.Request,
) (oauth2.AccessRequester, error) {
	return s.provider.NewAccessRequest(r.Context(), r, token_session.Stub())
}
