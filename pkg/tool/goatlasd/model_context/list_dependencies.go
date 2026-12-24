package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListDependencies(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Host,
) (*mcp.CallToolResult, error) {
	f := dependency_filter.New()

	if a.Host != "" {
		f.Host(a.Host)
	}

	v, e := s.service.Dependencies(x, f)

	if e != nil {
		return s.answerMessage(x, e, "dependencies not listed")
	}

	return response.SuccessAny(convert.DependencySlice(v))
}
