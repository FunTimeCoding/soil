package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) SetDeviceLabel(
	x context.Context,
	r server.SetDeviceLabelRequestObject,
) (server.SetDeviceLabelResponseObject, error) {
	result, e := s.service.SetDeviceLabel(x, r.Name, r.Key, r.Body.Value)

	if not_found.Is(e) {
		return server.SetDeviceLabel404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.SetDeviceLabel400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.SetDeviceLabel503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.SetDeviceLabel500JSONResponse(*s.answer(x, e)), nil
	}

	return server.SetDeviceLabel200JSONResponse(*convert.Label(result)), nil
}
