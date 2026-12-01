package model_context

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerWriting() {
	s.server.AddTool(
		mcp.NewTool(
			constant.PostMessage,
			mcp.WithDescription(
				"Post a message to a channel as the bot. Mentions reach users only, never roles or @everyone.",
			),
			mcp.WithString(
				"channel_id",
				mcp.Required(),
				mcp.Description("Channel identifier"),
			),
			mcp.WithString(
				generativeConstant.ParameterMessage,
				mcp.Required(),
				mcp.Description("Message text"),
			),
		),
		mcp.NewTypedToolHandler(s.PostMessage),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ReplyToMessage,
			mcp.WithDescription(
				"Reply to a message as the bot, referencing it.",
			),
			mcp.WithString(
				"channel_id",
				mcp.Required(),
				mcp.Description("Channel identifier"),
			),
			mcp.WithString(
				"message_id",
				mcp.Required(),
				mcp.Description("Identifier of the message to reply to"),
			),
			mcp.WithString(
				generativeConstant.ParameterMessage,
				mcp.Required(),
				mcp.Description("Reply text"),
			),
		),
		mcp.NewTypedToolHandler(s.ReplyToMessage),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.AddReaction,
			mcp.WithDescription(
				"Add an emoji reaction to a message as the bot.",
			),
			mcp.WithString(
				"channel_id",
				mcp.Required(),
				mcp.Description("Channel identifier"),
			),
			mcp.WithString(
				"message_id",
				mcp.Required(),
				mcp.Description("Message identifier"),
			),
			mcp.WithString(
				"emoji",
				mcp.Required(),
				mcp.Description("A Unicode emoji, or name:id for a custom one"),
			),
		),
		mcp.NewTypedToolHandler(s.AddReaction),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.SendDirectMessage,
			mcp.WithDescription(
				"Send a direct message as the bot to a user who shares a guild with it.",
			),
			mcp.WithString(
				"user_id",
				mcp.Required(),
				mcp.Description("User identifier"),
			),
			mcp.WithString(
				generativeConstant.ParameterMessage,
				mcp.Required(),
				mcp.Description("Message text"),
			),
		),
		mcp.NewTypedToolHandler(s.SendDirectMessage),
	)
}
