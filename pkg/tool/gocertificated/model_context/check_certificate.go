package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) checkCertificate(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.CheckCertificate,
) (*mcp.CallToolResult, error) {
	port := constant.DefaultPort

	if a.Port != nil {
		port = int(*a.Port)
	}

	result, e := s.service.CheckCertificate(
		x,
		a.Host,
		port,
		a.ServerName,
		a.Upgrade,
	)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(result)
}
