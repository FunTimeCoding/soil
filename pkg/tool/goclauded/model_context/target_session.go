package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/caller"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) targetSession(
	x context.Context,
	c *caller.Caller,
	target string,
) (string, *mcp.CallToolResult, error) {
	if target == "" {
		if c.Callsign == "" || c.SessionIdentifier == "" {
			result, e := response.Fail(constant.SessionUnresolved)

			return "", result, e
		}

		return c.SessionIdentifier, nil, nil
	}

	r, f := s.roster.ResolveSessionIdentifier(x, target)

	if f != nil {
		result, e := s.answer(x, f)

		return "", result, e
	}

	if r.Ambiguous() {
		result, e := response.Fail(
			"ambiguous: %q matches %d sessions",
			target,
			len(r.Matches),
		)

		return "", result, e
	}

	if !r.Found() {
		result, e := response.Fail("session not found: %s", target)

		return "", result, e
	}

	return r.Identifier(), nil, nil
}
