package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) getCertificate(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Serial,
) (*mcp.CallToolResult, error) {
	result, e := s.service.Certificate(x, a.Serial)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(convert.Certificate(result))
}
