package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) AwaitLoad(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.AwaitLoad,
) (*mcp.CallToolResult, error) {
	v, e := s.service.AwaitLoad(
		x,
		int(a.TabIdentifier),
		a.Selector,
		int(a.Timeout),
	)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(v)
}
