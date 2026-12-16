package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteTag(
	x context.Context,
	r server.DeleteTagRequestObject,
) (server.DeleteTagResponseObject, error) {
	e := s.service.DeleteTag(x, int(r.Identifier))

	if not_found.Is(e) {
		return server.DeleteTag404JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.DeleteTag403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteTag503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteTag500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteTag200Response{}, nil
}
