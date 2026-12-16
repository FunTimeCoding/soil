package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/convert"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListHosts(
	x context.Context,
	r server.ListHostsRequestObject,
) (server.ListHostsResponseObject, error) {
	var phrase string

	if r.Params.Query != nil {
		phrase = *r.Params.Query
	}

	result, e := s.service.Hosts(x, phrase)

	if unavailable.Is(e) {
		return server.ListHosts503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListHosts500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListHosts200JSONResponse(convert.Hosts(result)), nil
}
