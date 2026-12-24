package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/server"
)

func (s *Server) PostImpressions(
	x context.Context,
	r server.PostImpressionsRequestObject,
) (server.PostImpressionsResponseObject, error) {
	source := ""

	if r.Body.Source != nil {
		source = *r.Body.Source
	}

	captureTime := ""

	if r.Body.CreateTime != nil {
		captureTime = *r.Body.CreateTime
	}

	identifier, e := s.service.CreateImpression(
		x,
		r.Body.Content,
		source,
		captureTime,
	)

	if e != nil {
		return server.PostImpressions500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostImpressions200JSONResponse{Identifier: int(identifier)}, nil
}
