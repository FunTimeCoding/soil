package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerDiscovery() {
	s.server.AddTool(
		mcp.NewTool(
			constant.ListGuilds,
			mcp.WithDescription(
				"List the guilds (servers) the bot was invited into.",
			),
		),
		mcp.NewTypedToolHandler(s.ListGuilds),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListChannels,
			mcp.WithDescription(
				"List a guild's channels, categories and threads included.",
			),
			mcp.WithString(
				"guild_id",
				mcp.Required(),
				mcp.Description("Guild identifier"),
			),
		),
		mcp.NewTypedToolHandler(s.ListChannels),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.SearchMessages,
			mcp.WithDescription(
				"Search a guild's messages by content, oldest first.",
			),
			mcp.WithString(
				"guild_id",
				mcp.Required(),
				mcp.Description("Guild identifier"),
			),
			mcp.WithString(
				"query",
				mcp.Required(),
				mcp.Description("Text to search for"),
			),
			mcp.WithNumber(
				"limit",
				mcp.Description("Maximum results, at most 25 (default 25)"),
			),
		),
		mcp.NewTypedToolHandler(s.SearchMessages),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.SearchUsers,
			mcp.WithDescription(
				"Search a guild's members by the start of their username or nickname.",
			),
			mcp.WithString(
				"guild_id",
				mcp.Required(),
				mcp.Description("Guild identifier"),
			),
			mcp.WithString(
				"query",
				mcp.Required(),
				mcp.Description("Start of a username or nickname"),
			),
			mcp.WithNumber(
				"limit",
				mcp.Description("Maximum results (default 1000)"),
			),
		),
		mcp.NewTypedToolHandler(s.SearchUsers),
	)
}
