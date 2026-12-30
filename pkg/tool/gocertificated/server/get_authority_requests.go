package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
)

func (s *Server) GetAuthorityRequests(
	x context.Context,
	_ server.GetAuthorityRequestsRequestObject,
) (server.GetAuthorityRequestsResponseObject, error) {
	result, e := s.service.AuthorityRequests(x)

	if e != nil {
		return server.GetAuthorityRequests500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetAuthorityRequests200JSONResponse(
		convert.AuthorityRequests(result),
	), nil
}
