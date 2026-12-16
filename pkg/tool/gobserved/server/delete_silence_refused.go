package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) deleteSilenceRefused(
	x context.Context,
	e error,
) server.DeleteSilenceResponseObject {
	if not_selected.Is(e) || validation.Is(e) {
		return server.DeleteSilence400JSONResponse(*error_response.New(e))
	}

	if not_found.Is(e) {
		return server.DeleteSilence404JSONResponse(*error_response.New(e))
	}

	if unavailable.Is(e) {
		return server.DeleteSilence503JSONResponse(*error_response.New(e))
	}

	return server.DeleteSilence500JSONResponse(*s.answer(x, e))
}
