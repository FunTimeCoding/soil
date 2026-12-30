package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerRoot(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.RegisterRoot,
) (*mcp.CallToolResult, error) {
	result, e := s.service.RegisterRoot(
		x,
		&server.RootBody{Certificate: a.Certificate},
	)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(convert.Authority(result))
}
