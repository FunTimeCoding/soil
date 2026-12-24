package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetUpgrade(
	x context.Context,
	r server.GetUpgradeRequestObject,
) (server.GetUpgradeResponseObject, error) {
	result, e := s.system.Upgrade(x, r.Release, r.Source)

	if not_found.Is(e) {
		return server.GetUpgrade404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetUpgrade500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetUpgrade200JSONResponse(convert.UpgradeGroup(result)), nil
}
