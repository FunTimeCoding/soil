package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/context_change"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) UpdateConfigurationContext(
	x context.Context,
	r server.UpdateConfigurationContextRequestObject,
) (server.UpdateConfigurationContextResponseObject, error) {
	c := context_change.New()
	c.Weight = r.Body.Weight

	if r.Body.Payload != nil {
		c.Payload = *r.Body.Payload
	}

	if r.Body.Assignment != nil {
		c.Assignment = convert.Assignment(r.Body.Assignment)
	}

	result, e := s.service.UpdateConfigurationContext(x, r.Name, c)

	if not_found.Is(e) {
		return server.UpdateConfigurationContext404JSONResponse(
				*error_response.New(e),
			),
			nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.UpdateConfigurationContext400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.UpdateConfigurationContext503JSONResponse(
				*error_response.New(e),
			),
			nil
	}

	if e != nil {
		return server.UpdateConfigurationContext500JSONResponse(
				*s.answer(x, e),
			),
			nil
	}

	return server.UpdateConfigurationContext200JSONResponse(
			*convert.ConfigurationContext(result),
		),
		nil
}
