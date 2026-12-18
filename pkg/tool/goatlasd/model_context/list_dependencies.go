package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListDependencies(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Host,
) (*mcp.CallToolResult, error) {
	v, e := s.service.Dependencies(a.Host)

	if e != nil {
		return s.answerMessage(x, e, "dependencies not listed")
	}

	return response.SuccessAny(convert.DependencySlice(v))
}
