package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	discordResponse "github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListGuilds(
	x context.Context,
	_ mcp.CallToolRequest,
	_ struct{},
) (*mcp.CallToolResult, error) {
	result, e := s.service.Guilds(x)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		map[string]any{"guilds": discordResponse.NewGuildSlice(result)},
	)
}
