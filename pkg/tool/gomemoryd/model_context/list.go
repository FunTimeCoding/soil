package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) list(
	x context.Context,
	q mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	memoryType := q.GetString(constant.Type, "")
	tag := q.GetString(constant.Tag, "")
	scope := q.GetString(constant.Scope, "")
	memories, e := s.service.ListMemories(x, memoryType, tag, scope, true)

	if e != nil {
		return s.answer(x, e)
	}

	return response.Success(notation.MarshalIndent(memories))
}
