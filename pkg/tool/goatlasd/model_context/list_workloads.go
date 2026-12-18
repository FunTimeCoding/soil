package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListWorkloads(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Workloads,
) (*mcp.CallToolResult, error) {
	v, e := s.service.MatchingWorkloads(a.Host, a.Source, a.Package)

	if e != nil {
		return s.answerMessage(x, e, "workloads not listed")
	}

	return response.SuccessAny(convert.WorkloadSlice(v))
}
