package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) AddReaction(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.AddReaction,
) (*mcp.CallToolResult, error) {
	channel, e := parseIdentifier("channel_id", a.ChannelIdentifier)

	if e != nil {
		return response.Fail("%v", e)
	}

	message, f := parseIdentifier("message_id", a.MessageIdentifier)

	if f != nil {
		return response.Fail("%v", f)
	}

	if a.Emoji == "" {
		return response.Fail("emoji is required")
	}

	if g := s.service.React(x, channel, message, a.Emoji); g != nil {
		return s.answer(x, g)
	}

	return response.SuccessAny(
		map[string]any{"message_id": a.MessageIdentifier, "emoji": a.Emoji},
	)
}
