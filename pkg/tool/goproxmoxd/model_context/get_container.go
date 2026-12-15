package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) GetContainer(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.GetContainer,
) (*mcp.CallToolResult, error) {
	if a.Identifier == 0 {
		return response.Fail("identifier is required")
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	ct, e := s.service.GetContainer(x, instance, a.Identifier, a.Node)

	if e != nil {
		if not_found.Is(e) {
			return s.answer(x, e)
		}

		return s.answer(x, e)
	}

	return response.SuccessAny(convert.ContainerDetail(ct))
}
