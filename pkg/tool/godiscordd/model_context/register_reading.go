package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerReading() {
	s.server.AddTool(
		mcp.NewTool(
			constant.GetChannel,
			mcp.WithDescription("Get a channel by identifier."),
			mcp.WithString(
				"channel_id",
				mcp.Required(),
				mcp.Description("Channel identifier"),
			),
		),
		mcp.NewTypedToolHandler(s.GetChannel),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.GetChannelHistory,
			mcp.WithDescription(
				"Get a channel's messages, oldest first: the newest ones, or every one since a moment. An empty list can also mean the bot may not read the channel's history.",
			),
			mcp.WithString(
				"channel_id",
				mcp.Required(),
				mcp.Description("Channel identifier"),
			),
			mcp.WithNumber(
				"limit",
				mcp.Description(
					"Maximum messages (default 30); with since, the newest of them are kept",
				),
			),
			mcp.WithString(
				"since",
				mcp.Description(
					"Only messages from this moment on, as 2026-01-02 15:04 or RFC 3339",
				),
			),
		),
		mcp.NewTypedToolHandler(s.GetChannelHistory),
	)
}
