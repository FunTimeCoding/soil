package probe_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/network/probe_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Tool) Connect(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Connect,
) (*mcp.CallToolResult, error) {
	r, e := s.probe.Connect(x, a.Host, int(a.Port))

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(r)
}
