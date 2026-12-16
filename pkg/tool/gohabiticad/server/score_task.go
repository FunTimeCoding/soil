package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/convert"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ScoreTask(
	x context.Context,
	r server.ScoreTaskRequestObject,
) (server.ScoreTaskResponseObject, error) {
	result, e := s.service.Score(x, r.Identifier, string(r.Direction))

	if not_found.Is(e) {
		return server.ScoreTask404JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.ScoreTask403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ScoreTask503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ScoreTask500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ScoreTask200JSONResponse(*convert.ScoreResult(result)), nil
}
