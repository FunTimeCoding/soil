package server

import "net/http"

func (s *Server) token(
	w http.ResponseWriter,
	r *http.Request,
) {
	accessRequest, e := s.service.NewAccessRequest(r)

	if e != nil {
		s.service.WriteAccessError(r, w, e)

		return
	}

	if e = s.service.CheckRefresh(r.Context(), r, accessRequest); e != nil {
		s.service.WriteAccessError(r, w, e)

		return
	}

	if e = s.service.GrantMachine(accessRequest); e != nil {
		s.service.WriteAccessError(r, w, e)

		return
	}

	if e = s.service.NarrowAudience(accessRequest); e != nil {
		s.service.WriteAccessError(r, w, e)

		return
	}

	accessResponse, e := s.service.NewAccessResponse(r, accessRequest)

	if e != nil {
		s.service.WriteAccessError(r, w, e)

		return
	}

	s.service.WriteAccessResponse(r, w, accessRequest, accessResponse)
}
