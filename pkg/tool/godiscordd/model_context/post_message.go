package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/argument"
	discordResponse "github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) PostMessage(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.PostMessage,
) (*mcp.CallToolResult, error) {
	channel, e := parseIdentifier("channel_id", a.ChannelIdentifier)

	if e != nil {
		return response.Fail("%v", e)
	}

	if a.Message == "" {
		return response.Fail("message is required")
	}

	result, f := s.service.Post(x, channel, a.Message)

	if f != nil {
		return s.answer(x, f)
	}

	return response.SuccessAny(discordResponse.NewMessage(result))
}
