package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) announce(
	x context.Context,
	q mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	topic, e := q.RequireString(constant.Topic)

	if e != nil {
		return response.Fail("topic is required: %v", e)
	}

	var files []string

	if raw, okay := q.GetArguments()[constant.Files]; okay {
		if list, okay := raw.([]any); okay {
			for _, item := range list {
				if str, okay := item.(string); okay {
					files = append(files, str)
				}
			}
		}
	}

	c, g := s.resolveCaller(x, constant.Announce)

	if g != nil {
		return s.answer(x, g)
	}

	if c.Callsign == "" {
		return response.Fail(constant.SessionUnknown)
	}

	if f := s.roster.Announce(
		x,
		c.SessionIdentifier,
		c.Callsign,
		topic,
		join.NewLine(files),
	); f != nil {
		if not_found.Is(f) {
			return response.Fail(f.Error())
		}

		return s.answer(x, f)
	}

	return response.Success(
		join.NewLine(
			[]string{
				fmt.Sprintf("Announced as %s: %s", c.Callsign, topic),
				s.memory.ContextPanel(x, c.SessionIdentifier),
			},
		),
	)
}
