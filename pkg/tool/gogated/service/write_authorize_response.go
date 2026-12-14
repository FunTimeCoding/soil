package service

import (
	"authelia.com/provider/oauth2"
	"net/http"
)

func (s *Service) WriteAuthorizeResponse(
	r *http.Request,
	w http.ResponseWriter,
	authorizeRequest oauth2.AuthorizeRequester,
	authorizeResponse oauth2.AuthorizeResponder,
) {
	s.provider.WriteAuthorizeResponse(
		r.Context(),
		w,
		authorizeRequest,
		authorizeResponse,
	)
}
