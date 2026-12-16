package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListSightings(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.Sightings,
) (*mcp.CallToolResult, error) {
	v, e := s.service.MatchingSightings(a.Place, a.Unclaimed)

	if e != nil {
		return s.answerMessage(x, e, "sightings not listed")
	}

	return response.SuccessAny(convert.SightingSlice(v))
}
