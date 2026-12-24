package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/lease_filter"
)

func (s *Server) ListLeases(
	x context.Context,
	r server.ListLeasesRequestObject,
) (server.ListLeasesResponseObject, error) {
	f := lease_filter.New()

	if r.Params.Host != nil {
		f.Host(*r.Params.Host)
	}

	if r.Params.Unclaimed != nil && *r.Params.Unclaimed {
		f.Unclaimed()
	}

	v, e := s.service.Leases(x, f)

	if e != nil {
		return server.ListLeases500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListLeases200JSONResponse(convert.LeaseSlice(v)), nil
}
