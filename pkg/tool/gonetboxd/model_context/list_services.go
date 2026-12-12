package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListServices(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ServiceFilter,
) (*mcp.CallToolResult, error) {
	result, e := s.service.Services(x, a.Device, a.VirtualMachine)

	if e != nil {
		return s.answerMessage(x, e, "services not listed")
	}

	return response.SuccessAny(convert.Services(result))
}
