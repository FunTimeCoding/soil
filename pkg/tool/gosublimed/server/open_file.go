package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) OpenFile(
	x context.Context,
	r server.OpenFileRequestObject,
) (server.OpenFileResponseObject, error) {
	v, e := s.service.OpenFile(x, r.Body.FilePath)

	if validation.Is(e) {
		return server.OpenFile400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.OpenFile503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.OpenFile500JSONResponse(*s.answer(x, e)), nil
	}

	return server.OpenFile200JSONResponse(*convertView(v)), nil
}
