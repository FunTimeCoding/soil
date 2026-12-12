package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) DeleteService(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Identifier,
) (*mcp.CallToolResult, error) {
	if e := s.service.DeleteService(x, int64(a.Identifier)); e != nil {
		return s.answerMessage(x, e, "service not deleted")
	}

	return response.Success("service deleted")
}
