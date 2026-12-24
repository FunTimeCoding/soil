package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListWorkloads(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Workloads,
) (*mcp.CallToolResult, error) {
	f := workload_filter.New()

	if a.Host != "" {
		f.Host(a.Host)
	}

	if a.Source != "" {
		f.Source(a.Source)
	}

	if a.Package != "" {
		f.Package(a.Package)
	}

	v, e := s.service.Workloads(x, f)

	if e != nil {
		return s.answerMessage(x, e, "workloads not listed")
	}

	return response.SuccessAny(convert.WorkloadSlice(v))
}
