package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) completeAuthority(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.CompleteAuthority,
) (*mcp.CallToolResult, error) {
	result, e := s.service.CompleteAuthority(x, a.Name, a.Certificate)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(convert.Authority(result))
}
