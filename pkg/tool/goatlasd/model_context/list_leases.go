package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/lease_filter"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListLeases(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Leases,
) (*mcp.CallToolResult, error) {
	f := lease_filter.New()

	if a.Host != "" {
		f.Host(a.Host)
	}

	if a.Unclaimed {
		f.Unclaimed()
	}

	v, e := s.service.Leases(x, f)

	if e != nil {
		return s.answerMessage(x, e, "leases not listed")
	}

	return response.SuccessAny(convert.LeaseSlice(v))
}
