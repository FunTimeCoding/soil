package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) removeContext(
	x context.Context,
	q mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	collection, e := q.RequireString(constant.Collection)

	if e != nil {
		return response.Fail("collection is required: %v", e)
	}

	pathPrefix, f := q.RequireString(constant.PathPrefix)

	if f != nil {
		return response.Fail("path_prefix is required: %v", f)
	}

	removed, g := s.service.RemoveContext(x, collection, pathPrefix)

	if g != nil {
		return s.answer(x, g)
	}

	if removed {
		return response.Success(
			"context removed: %s %s",
			collection,
			pathPrefix,
		)
	}

	return response.Fail("context not found: %s %s", collection, pathPrefix)
}
