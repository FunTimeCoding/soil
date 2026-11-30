package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/argument"
	discordResponse "github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ReplyToMessage(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ReplyToMessage,
) (*mcp.CallToolResult, error) {
	channel, e := parseIdentifier("channel_id", a.ChannelIdentifier)

	if e != nil {
		return response.Fail("%v", e)
	}

	original, f := parseIdentifier("message_id", a.MessageIdentifier)

	if f != nil {
		return response.Fail("%v", f)
	}

	if a.Message == "" {
		return response.Fail("message is required")
	}

	result, g := s.service.Reply(x, channel, original, a.Message)

	if g != nil {
		return s.answer(x, g)
	}

	return response.SuccessAny(discordResponse.NewMessage(result))
}
