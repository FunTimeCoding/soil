package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostEmbed(
	x context.Context,
	_ server.PostEmbedRequestObject,
) (server.PostEmbedResponseObject, error) {
	result, e := s.service.Embed(x)

	if unavailable.Is(e) {
		return server.PostEmbed503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PostEmbed500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostEmbed200JSONResponse{
		Documents: result.Documents,
		Chunks:    result.Chunks,
	}, nil
}
