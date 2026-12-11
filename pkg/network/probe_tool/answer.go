package probe_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Tool) answer(
	x context.Context,
	e error,
) (*mcp.CallToolResult, error) {
	return response.Answer(x, s.reporter, e)
}
