package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetAffectedSystems(
	x context.Context,
	r server.GetAffectedSystemsRequestObject,
) (server.GetAffectedSystemsResponseObject, error) {
	result, e := s.system.Affected(x, r.Identifier)

	if validation.Is(e) {
		return server.GetAffectedSystems400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetAffectedSystems500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetAffectedSystems200JSONResponse(
		*convert.AffectedSystems(result),
	), nil
}
