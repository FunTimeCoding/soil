package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
)

func (s *Server) ListLeases(
	x context.Context,
	r server.ListLeasesRequestObject,
) (server.ListLeasesResponseObject, error) {
	var place string

	if r.Params.Host != nil {
		place = *r.Params.Host
	}

	v, e := s.service.MatchingLeases(
		place,
		r.Params.Unclaimed != nil && *r.Params.Unclaimed,
	)

	if e != nil {
		return server.ListLeases500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListLeases200JSONResponse(convert.LeaseSlice(v)), nil
}
