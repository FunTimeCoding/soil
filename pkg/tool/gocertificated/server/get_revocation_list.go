package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetRevocationList(
	x context.Context,
	r server.GetRevocationListRequestObject,
) (server.GetRevocationListResponseObject, error) {
	result, e := s.service.RevocationList(x, r.Params.Authority)

	if validation.Is(e) {
		return server.GetRevocationList400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetRevocationList404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetRevocationList500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetRevocationList200TextResponse(result), nil
}
