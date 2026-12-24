package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) listMetadata(
	x context.Context,
	q mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	collection, e := q.RequireString(constant.Collection)

	if e != nil {
		return response.Fail("collection is required: %v", e)
	}

	key := q.GetString(constant.Key, "")

	if key != "" {
		facets, f := s.service.CollectionKeyFacets(x, collection, key)

		if f != nil {
			return s.answer(x, f)
		}

		return response.Success(notation.MarshalIndent(facets))
	}

	facets, g := s.service.CollectionFacets(x, collection, nil)

	if g != nil {
		return s.answer(x, g)
	}

	return response.Success(notation.MarshalIndent(facets))
}
