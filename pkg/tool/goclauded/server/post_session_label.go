package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostSessionLabel(
	x context.Context,
	r server.PostSessionLabelRequestObject,
) (server.PostSessionLabelResponseObject, error) {
	var from string

	if r.Body.From != nil {
		from = *r.Body.From
	}

	var value string

	if r.Body.Value != nil {
		value = *r.Body.Value
	}

	var action server.LabelAction

	if r.Body.Action != nil {
		action = *r.Body.Action
	}

	var change string
	var e error

	switch {
	case r.Body.Expect != nil:
		change, e = s.label.SwapLabel(
			x,
			r.Identifier,
			from,
			r.Body.Key,
			*r.Body.Expect,
			value,
		)
	case action == server.Add:
		change, e = s.label.AddLabel(
			x,
			r.Identifier,
			from,
			"",
			r.Body.Key,
			value,
		)
	case action == server.Remove:
		change, e = s.label.RemoveLabel(
			x,
			r.Identifier,
			from,
			"",
			r.Body.Key,
			value,
		)
	default:
		change, e = s.label.SetLabel(
			x,
			r.Identifier,
			from,
			"",
			r.Body.Key,
			value,
		)
	}

	if e != nil {
		if forbidden.Is(e) {
			return server.PostSessionLabel403JSONResponse(
				*error_response.New(e),
			), nil
		}

		if conflict.Is(e) {
			return server.PostSessionLabel409JSONResponse(
				*error_response.New(e),
			), nil
		}

		return server.PostSessionLabel500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostSessionLabel200JSONResponse(
		server.LabelResponse{Change: change},
	), nil
}
