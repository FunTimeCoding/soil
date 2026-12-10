package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) RollbackContainerSnapshot(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.RollbackContainerSnapshot,
) (*mcp.CallToolResult, error) {
	if a.Identifier == 0 {
		return response.Fail("identifier is required")
	}

	if a.Name == "" {
		return response.Fail("name is required")
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.captureDetail(x, e)
	}

	taskIdentifier, e := s.service.RollbackContainerSnapshot(
		x,
		instance,
		a.Identifier,
		a.Node,
		a.Name,
	)

	if e != nil {
		if not_found.Is(e) {
			return s.captureDetail(x, e)
		}

		return s.captureDetail(x, e)
	}

	return response.SuccessAny(map[string]string{"task_id": taskIdentifier})
}
