package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/argument"
	discordResponse "github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListChannels(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ListChannels,
) (*mcp.CallToolResult, error) {
	guild, e := parseIdentifier("guild_id", a.GuildIdentifier)

	if e != nil {
		return response.Fail("%v", e)
	}

	result, f := s.service.Channels(x, guild)

	if f != nil {
		return s.answer(x, f)
	}

	return response.SuccessAny(
		map[string]any{"channels": discordResponse.NewChannelSlice(result)},
	)
}
