package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/convert"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) EquipGear(
	x context.Context,
	r server.EquipGearRequestObject,
) (server.EquipGearResponseObject, error) {
	result, e := s.service.Equip(x, r.Key)

	if not_found.Is(e) {
		return server.EquipGear404JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.EquipGear403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.EquipGear503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.EquipGear500JSONResponse(*s.answer(x, e)), nil
	}

	return server.EquipGear200JSONResponse(*convert.Gear(result)), nil
}
