package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListPlaces(
	x context.Context,
	_ mcp.CallToolRequest,
	_ struct{},
) (*mcp.CallToolResult, error) {
	v, e := s.service.Places()

	if e != nil {
		return s.answerMessage(x, e, "places not listed")
	}

	return response.SuccessAny(convert.PlaceSlice(v))
}
