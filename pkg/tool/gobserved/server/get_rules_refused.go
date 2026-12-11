package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func (s *Server) getRulesRefused(
	x context.Context,
	e error,
) server.GetRulesResponseObject {
	if not_selected.Is(e) || validation.Is(e) {
		return server.GetRules400JSONResponse{Error: e.Error()}
	}

	if not_found.Is(e) {
		return server.GetRules404JSONResponse{Error: e.Error()}
	}

	if unavailable.Is(e) {
		return server.GetRules503JSONResponse{Error: e.Error()}
	}

	return server.GetRules500JSONResponse(*s.answer(x, e))
}
