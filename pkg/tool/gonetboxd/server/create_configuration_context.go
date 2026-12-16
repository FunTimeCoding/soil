package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateConfigurationContext(
	x context.Context,
	r server.CreateConfigurationContextRequestObject,
) (server.CreateConfigurationContextResponseObject, error) {
	weight := constant.ConfigurationContextWeight

	if r.Body.Weight != nil {
		weight = *r.Body.Weight
	}

	result, e := s.service.CreateConfigurationContext(
		x,
		r.Body.Name,
		weight,
		r.Body.Payload,
		convert.Assignment(r.Body.Assignment),
	)

	if not_found.Is(e) {
		return server.CreateConfigurationContext404JSONResponse(
				*error_response.New(e),
			),
			nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.CreateConfigurationContext400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.CreateConfigurationContext503JSONResponse(
				*error_response.New(e),
			),
			nil
	}

	if e != nil {
		return server.CreateConfigurationContext500JSONResponse(
				*s.answer(x, e),
			),
			nil
	}

	return server.CreateConfigurationContext201JSONResponse(
			*convert.ConfigurationContext(result),
		),
		nil
}
