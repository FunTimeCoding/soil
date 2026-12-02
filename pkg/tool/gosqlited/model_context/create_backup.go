package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/convert"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) createBackup(
	x context.Context,
	_ mcp.CallToolRequest,
	_ struct{},
) (*mcp.CallToolResult, error) {
	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	b, e := s.backup.Create(x, instance)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(convert.Backup(b))
}
