package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/argument"
	discordResponse "github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) SearchMessages(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.SearchMessages,
) (*mcp.CallToolResult, error) {
	guild, e := parseIdentifier("guild_id", a.GuildIdentifier)

	if e != nil {
		return response.Fail("%v", e)
	}

	if a.Query == "" {
		return response.Fail("query is required")
	}

	result, f := s.service.SearchMessages(x, guild, a.Query, a.Limit)

	if f != nil {
		return s.answer(x, f)
	}

	return response.SuccessAny(
		map[string]any{"messages": discordResponse.NewMessageSlice(result)},
	)
}
