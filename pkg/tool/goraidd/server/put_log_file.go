package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PutLogFile(
	x context.Context,
	r server.PutLogFileRequestObject,
) (server.PutLogFileResponseObject, error) {
	e := s.service.StoreLogFile(r.Name, r.Body)

	if validation.Is(e) {
		return server.PutLogFile400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PutLogFile500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PutLogFile201Response{}, nil
}
