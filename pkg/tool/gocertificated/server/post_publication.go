package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostPublication(
	x context.Context,
	_ server.PostPublicationRequestObject,
) (server.PostPublicationResponseObject, error) {
	commit, change, e := s.service.Publish(x)

	if unavailable.Is(e) {
		return server.PostPublication503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PostPublication500JSONResponse(*s.answer(x, e)), nil
	}

	result := server.PublicationResponse{Pending: convert.Changes(change)}

	if commit != "" {
		result.Commit = &commit
	}

	return server.PostPublication200JSONResponse(result), nil
}
