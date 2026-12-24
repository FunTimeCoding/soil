package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/generated/server"
)

func (s *Server) GetStatus(
	x context.Context,
	_ server.GetStatusRequestObject,
) (server.GetStatusResponseObject, error) {
	v, e := s.service.Status(x)

	if e != nil {
		return server.GetStatus500JSONResponse(*s.answer(x, e)), nil
	}

	result := server.GetStatus200JSONResponse{
		Events:    v.Events,
		Snapshots: v.Snapshots,
		Marks:     v.Marks,
	}

	if v.LastEvent != nil {
		result.LastEvent = new(v.LastEvent.Format(constant.DateFormat))
	}

	return result, nil
}
