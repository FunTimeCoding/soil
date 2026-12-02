package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) restoreBackup(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Backup,
) (*mcp.CallToolResult, error) {
	if a.Backup == "" {
		return response.Fail("backup is required")
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	path, e := s.backup.Restore(x, instance, a.Backup)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		server.RestoreResult{Instance: instance, Backup: a.Backup, Path: path},
	)
}
