package model_context

import (
	"context"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) deleteCollection(
	x context.Context,
	q mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	name, e := q.RequireString(generativeConstant.ParameterName)

	if e != nil {
		return response.Fail("name is required: %v", e)
	}

	deleted, f := s.service.DeleteCollection(x, name)

	if f != nil {
		return s.answer(x, f)
	}

	if deleted {
		return response.Success("collection %s deleted", name)
	}

	return response.Fail("collection not found: %s", name)
}
