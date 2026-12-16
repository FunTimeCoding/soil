package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListPlacements(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Placements,
) (*mcp.CallToolResult, error) {
	v, e := s.service.MatchingPlacements(a.Place, a.Source, a.Package)

	if e != nil {
		return s.answerMessage(x, e, "placements not listed")
	}

	return response.SuccessAny(convert.PlacementSlice(v))
}
