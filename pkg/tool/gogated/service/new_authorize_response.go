package service

import (
	"authelia.com/provider/oauth2"
	"net/http"
)

func (s *Service) NewAuthorizeResponse(
	r *http.Request,
	q oauth2.AuthorizeRequester,
	i oauth2.Session,
) (oauth2.AuthorizeResponder, error) {
	q.SetSession(i)

	return s.provider.NewAuthorizeResponse(r.Context(), q, i)
}
