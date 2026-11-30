package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/argument"
	discordResponse "github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) GetChannel(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.GetChannel,
) (*mcp.CallToolResult, error) {
	channel, e := parseIdentifier("channel_id", a.ChannelIdentifier)

	if e != nil {
		return response.Fail("%v", e)
	}

	result, f := s.service.Channel(x, channel)

	if f != nil {
		return s.answer(x, f)
	}

	return response.SuccessAny(discordResponse.NewChannel(result))
}
