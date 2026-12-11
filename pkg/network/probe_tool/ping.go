package probe_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/probe_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Tool) Ping(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Ping,
) (*mcp.CallToolResult, error) {
	count := constant.PingCount

	if a.Count != nil {
		count = int(*a.Count)
	}

	r, e := s.probe.Ping(x, a.Host, count)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(r)
}
