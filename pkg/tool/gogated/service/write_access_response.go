package service

import (
	"authelia.com/provider/oauth2"
	"net/http"
)

func (s *Service) WriteAccessResponse(
	r *http.Request,
	w http.ResponseWriter,
	accessRequest oauth2.AccessRequester,
	accessResponse oauth2.AccessResponder,
) {
	s.provider.WriteAccessResponse(
		r.Context(),
		w,
		accessRequest,
		accessResponse,
	)
}
