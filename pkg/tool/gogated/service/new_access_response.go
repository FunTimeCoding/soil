package service

import (
	"authelia.com/provider/oauth2"
	"net/http"
)

func (s *Service) NewAccessResponse(
	r *http.Request,
	accessRequest oauth2.AccessRequester,
) (oauth2.AccessResponder, error) {
	return s.provider.NewAccessResponse(r.Context(), accessRequest)
}
