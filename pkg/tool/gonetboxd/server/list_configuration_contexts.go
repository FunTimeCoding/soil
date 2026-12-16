package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListConfigurationContexts(
	x context.Context,
	_ server.ListConfigurationContextsRequestObject,
) (server.ListConfigurationContextsResponseObject, error) {
	result, e := s.service.ConfigurationContexts(x)

	if unavailable.Is(e) {
		return server.ListConfigurationContexts503JSONResponse(
				*error_response.New(e),
			),
			nil
	}

	if e != nil {
		return server.ListConfigurationContexts500JSONResponse(*s.answer(x, e)),
			nil
	}

	return server.ListConfigurationContexts200JSONResponse(
			convert.ConfigurationContexts(result),
		),
		nil
}
