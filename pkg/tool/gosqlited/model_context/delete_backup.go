package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) deleteBackup(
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

	if f := s.backup.Delete(instance, a.Backup); f != nil {
		return s.answer(x, f)
	}

	return response.Success(
		fmt.Sprintf(constant.BackupDeleted, a.Backup, instance),
	)
}
