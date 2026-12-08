package model_context

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerTabs() {
	s.server.AddTool(
		mcp.NewTool(
			constant.ListTabs,
			mcp.WithDescription(
				"List all open browser tabs with title, URL, and tab ID. Cross-origin iframes are separate targets and listed after the tabs (type iframe, parent set to the owning tab ID) - all tools accept their IDs and URLs like tabs.",
			),
		),
		mcp.NewTypedToolHandler(s.ListTabs),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.TabState,
			mcp.WithDescription(
				"Report whether each page tab is loaded. Answers complete, loading or interactive straight from the tab, and asleep when its renderer is frozen and does not answer at all - a frozen tab refuses every page-level call, so a tool aimed at one waits out its bound and fails. By default only tabs that are not loaded are listed, with counts for the rest. Use before assuming a tab opened by create_tab is ready, and when a call against a tab fails for no visible reason.",
			),
			mcp.WithString(
				"tab_id",
				mcp.Description("Report one tab by ID instead of every tab"),
			),
			mcp.WithString(
				generativeConstant.ParameterTitle,
				mcp.Description("Report one tab by title substring"),
			),
			mcp.WithString(
				"url",
				mcp.Description("Report one tab by URL substring"),
			),
			mcp.WithBoolean(
				constant.IncludeLoaded,
				mcp.Description(
					"When reporting every tab, list the loaded ones too; a tab asked for by name is always reported",
				),
			),
		),
		mcp.NewTypedToolHandler(s.TabState),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.CreateTab,
			mcp.WithDescription("Open a new browser tab to a URL."),
			mcp.WithString(
				"url",
				mcp.Required(),
				mcp.Description("URL to open"),
			),
		),
		mcp.NewTypedToolHandler(s.CreateTab),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.CloseTab,
			mcp.WithDescription("Close a browser tab."),
			mcp.WithString("tab_id", mcp.Description("Target tab by ID")),
			mcp.WithString(
				"title",
				mcp.Description("Target tab by title substring"),
			),
			mcp.WithString(
				"url",
				mcp.Description("Target tab or iframe target by URL substring"),
			),
		),
		mcp.NewTypedToolHandler(s.CloseTab),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Wake,
			mcp.WithDescription(
				"Wake a sleeping browser tab by activating it. Brings the tab to the foreground.",
			),
			mcp.WithString("tab_id", mcp.Description("Target tab by ID")),
			mcp.WithString(
				"title",
				mcp.Description("Target tab by title substring"),
			),
			mcp.WithString(
				"url",
				mcp.Description("Target tab or iframe target by URL substring"),
			),
		),
		mcp.NewTypedToolHandler(s.Wake),
	)
}
