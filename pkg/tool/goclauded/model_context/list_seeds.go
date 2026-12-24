package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) listSeeds(
	x context.Context,
	_ mcp.CallToolRequest,
	_ struct{},
) (*mcp.CallToolResult, error) {
	seeds, e := s.seeds.Seeds(x)

	if e != nil {
		return response.Answer(x, s.reporter, e)
	}

	var result []map[string]any

	for _, v := range seeds {
		result = append(
			result,
			map[string]any{
				"name":        v.Name,
				"path":        v.Path,
				"position":    v.Position,
				"modify_time": v.ModifyTime,
			},
		)
	}

	return response.SuccessAny(result)
}
