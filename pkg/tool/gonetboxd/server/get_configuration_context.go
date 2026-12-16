package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetConfigurationContext(
	x context.Context,
	r server.GetConfigurationContextRequestObject,
) (server.GetConfigurationContextResponseObject, error) {
	result, e := s.service.ConfigurationContext(x, r.Name)

	if not_found.Is(e) {
		return server.GetConfigurationContext404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.GetConfigurationContext503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.GetConfigurationContext500JSONResponse(*s.answer(x, e)),
			nil
	}

	return server.GetConfigurationContext200JSONResponse(
			*convert.ConfigurationContext(result),
		),
		nil
}
