package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
	"github.com/prometheus/common/model"
	"time"
)

func (s *Server) GetSessionsCalls(
	x context.Context,
	r server.GetSessionsCallsRequestObject,
) (server.GetSessionsCallsResponseObject, error) {
	var since time.Time

	if r.Params.Since != nil {
		d, e := model.ParseDuration(*r.Params.Since)

		if e != nil {
			return server.GetSessionsCalls400JSONResponse(
				*error_response.New(
					validation.New(
						"since is not a duration (24h, 7d): %s",
						*r.Params.Since,
					),
				),
			), nil
		}

		since = time.Now().Add(-time.Duration(d))
	}

	calls, e := s.transcript.ToolCallsMatching(x, r.Params.Tool, since)

	if e != nil {
		return server.GetSessionsCalls500JSONResponse(*s.answer(x, e)), nil
	}

	result := server.CallsResponse{Calls: []server.SessionCall{}}

	for _, c := range calls {
		result.Calls = append(
			result.Calls,
			server.SessionCall{
				Session:    c.SessionIdentifier,
				Identifier: c.CallIdentifier,
				Tool:       c.Tool,
				Input:      c.Input,
				Failed:     c.Failed,
				Timestamp:  c.CallTime,
			},
		)
	}

	return server.GetSessionsCalls200JSONResponse(result), nil
}
