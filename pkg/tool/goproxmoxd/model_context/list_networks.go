package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListNetworks(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ListNetworks,
) (*mcp.CallToolResult, error) {
	if a.Node == "" {
		return response.Fail("node is required")
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.captureDetail(x, e)
	}

	networks, e := s.service.ListNetworks(x, instance, a.Node)

	if e != nil {
		return s.captureDetail(x, e)
	}

	return response.SuccessAny(networks)
}
