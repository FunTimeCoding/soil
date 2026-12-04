package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
	"github.com/ory/fosite"
	"net/http"
)

func (s *Service) NewAccessRequest(
	r *http.Request,
) (fosite.AccessRequester, error) {
	return s.provider.NewAccessRequest(r.Context(), r, token_session.Stub())
}
