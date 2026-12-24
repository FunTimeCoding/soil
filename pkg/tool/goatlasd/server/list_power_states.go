package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
)

func (s *Server) ListPowerStates(
	x context.Context,
	_ server.ListPowerStatesRequestObject,
) (server.ListPowerStatesResponseObject, error) {
	v, e := s.service.PowerStates(x)

	if e != nil {
		return server.ListPowerStates500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListPowerStates200JSONResponse(convert.PowerStateSlice(v)), nil
}
