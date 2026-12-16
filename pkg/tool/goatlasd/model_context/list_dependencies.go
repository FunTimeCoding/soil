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
	a argument.Place,
) (*mcp.CallToolResult, error) {
	v, e := s.service.DependenciesAt(a.Place)

	if e != nil {
		return s.answerMessage(x, e, "dependencies not listed")
	}

	return response.SuccessAny(convert.DependencySlice(v))
}
