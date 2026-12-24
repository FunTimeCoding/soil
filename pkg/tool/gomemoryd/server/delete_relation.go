package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteRelation(
	x context.Context,
	r server.DeleteRelationRequestObject,
) (server.DeleteRelationResponseObject, error) {
	removed, e := s.service.DeleteRelation(
		x,
		r.Params.SourceIdentifier,
		r.Params.TargetIdentifier,
	)

	if e != nil {
		return server.DeleteRelation500JSONResponse(*s.answer(x, e)), nil
	}

	if !removed {
		return server.DeleteRelation404JSONResponse(
			*error_response.New(not_found.Format("relation not found")),
		), nil
	}

	return server.DeleteRelation200Response{}, nil
}
