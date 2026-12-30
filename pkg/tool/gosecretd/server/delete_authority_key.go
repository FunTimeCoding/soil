package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteAuthorityKey(
	x context.Context,
	r server.DeleteAuthorityKeyRequestObject,
) (server.DeleteAuthorityKeyResponseObject, error) {
	e := s.service.DeleteAuthorityKey(x, r.Key)

	if validation.Is(e) {
		return server.DeleteAuthorityKey400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteAuthorityKey503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteAuthorityKey500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteAuthorityKey204Response{}, nil
}
