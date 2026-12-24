package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) SetChannelHeader(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.SetChannelHeader,
) (*mcp.CallToolResult, error) {
	if a.ChannelIdentifier == "" && a.ChannelName == "" {
		return response.Fail("channel_id or channel_name is required")
	}

	ch, e := s.service.ResolveChannel(x, a.ChannelIdentifier, a.ChannelName)

	if e != nil {
		return s.answer(x, e)
	}

	updated, e := s.service.SetChannelHeader(x, ch, a.Header)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		map[string]any{
			"id":     updated.Id,
			"name":   updated.Name,
			"header": updated.Header,
		},
	)
}
