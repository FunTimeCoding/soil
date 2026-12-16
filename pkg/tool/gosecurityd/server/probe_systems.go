package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ProbeSystems(
	x context.Context,
	r server.ProbeSystemsRequestObject,
) (server.ProbeSystemsResponseObject, error) {
	if s.feed == nil {
		return server.ProbeSystems500JSONResponse(
			*s.answer(x, not_configured.Format(constant.FeedUnset)),
		), nil
	}

	var host string

	if r.Body.Host != nil {
		host = *r.Body.Host
	}

	outcomes, e := s.feed.Probe(x, host)

	if not_found.Is(e) {
		return server.ProbeSystems404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ProbeSystems503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ProbeSystems500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ProbeSystems200JSONResponse(convert.ProbeResult(outcomes)), nil
}
