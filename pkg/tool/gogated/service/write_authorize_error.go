package service

import (
	"authelia.com/provider/oauth2"
	"net/http"
)

func (s *Service) WriteAuthorizeError(
	r *http.Request,
	w http.ResponseWriter,
	authorizeRequest oauth2.AuthorizeRequester,
	e error,
) {
	s.provider.WriteAuthorizeError(r.Context(), w, authorizeRequest, e)
}
