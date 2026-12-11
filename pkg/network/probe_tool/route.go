package probe_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/network/probe_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Tool) Route(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Route,
) (*mcp.CallToolResult, error) {
	r, e := s.probe.Route(x, a.Destination)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(r)
}
