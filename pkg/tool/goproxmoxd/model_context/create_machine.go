package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/model_context/argument/create_machine"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) CreateMachine(
	x context.Context,
	_ mcp.CallToolRequest,
	a create_machine.Machine,
) (*mcp.CallToolResult, error) {
	if a.Node == "" {
		return response.Fail("node is required")
	}

	if a.Name == "" {
		return response.Fail("name is required")
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.captureDetail(x, e)
	}

	identifier, e := s.service.CreateMachine(x, instance, &a)

	if e != nil {
		if validation.Is(e) {
			return s.captureDetail(x, e)
		}

		return s.captureDetail(x, e)
	}

	return response.SuccessAny(
		map[string]any{"identifier": identifier, "status": "created"},
	)
}
