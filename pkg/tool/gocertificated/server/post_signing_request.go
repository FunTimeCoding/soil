package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostSigningRequest(
	x context.Context,
	r server.PostSigningRequestRequestObject,
) (server.PostSigningRequestResponseObject, error) {
	result, e := s.service.SignRequest(x, r.Body)

	if validation.Is(e) {
		return server.PostSigningRequest400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.PostSigningRequest404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PostSigningRequest500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostSigningRequest200JSONResponse(
		*convert.Certificate(result),
	), nil
}
