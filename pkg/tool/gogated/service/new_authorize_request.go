package service

import (
	"authelia.com/provider/oauth2"
	"net/http"
)

func (s *Service) NewAuthorizeRequest(
	r *http.Request,
) (oauth2.AuthorizeRequester, error) {
	return s.provider.NewAuthorizeRequest(r.Context(), r)
}
