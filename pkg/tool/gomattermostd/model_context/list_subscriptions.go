package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/argument"
	mattermostResponse "github.com/funtimecoding/soil/pkg/tool/gomattermostd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) ListSubscriptions(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ListSubscriptions,
) (*mcp.CallToolResult, error) {
	if a.Callsign == "" {
		return response.Fail("callsign is required")
	}

	result, e := s.service.Subscriptions(x, a.Callsign)

	if e != nil {
		return s.answer(x, e)
	}

	rows := make([]*mattermostResponse.Subscription, len(result))

	for i, v := range result {
		rows[i] = mattermostResponse.NewSubscription(
			v.RootIdentifier,
			v.Label(),
			v.ChannelIdentifier,
			formatTime(v.LastEventTime),
		)
	}

	return response.SuccessAny(map[string]any{"subscriptions": rows})
}
