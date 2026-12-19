package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
	"time"
)

func (s *Server) PostGenerate(
	x context.Context,
	r server.PostGenerateRequestObject,
) (server.PostGenerateResponseObject, error) {
	date := time.Now()

	if r.Body.Date != nil {
		date = *r.Body.Date
	}

	v, e := s.service.Generate(x, r.Body.Files, date)

	if validation.Is(e) {
		return server.PostGenerate400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.PostGenerate404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PostGenerate500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostGenerate200JSONResponse{
		Path:     v.Path,
		TidCount: v.TidCount,
	}, nil
}
