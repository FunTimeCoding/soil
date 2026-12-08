package model_context

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerReading() {
	s.server.AddTool(
		mcp.NewTool(
			constant.Snapshot,
			mcp.WithDescription(
				"Take an accessibility tree snapshot of a browser tab. Returns structured text with UIDs for each element. Targets the active tab by default. Cross-origin iframe content appears as a bare Iframe node - snapshot the iframe target itself (listed in the result footer and in list_tabs) to read it.",
			),
			mcp.WithString(
				"tab_id",
				mcp.Description(
					"Target tab or iframe target by ID (from list_tabs)",
				),
			),
			mcp.WithString(
				"title",
				mcp.Description("Target tab by title substring"),
			),
			mcp.WithString(
				"url",
				mcp.Description("Target tab or iframe target by URL substring"),
			),
		),
		mcp.NewTypedToolHandler(s.Snapshot),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Screenshot,
			mcp.WithDescription(
				"Capture a screenshot of a browser tab. Saves to a temporary file and returns the path for viewing. Targets the active tab by default.",
			),
			mcp.WithString(
				"tab_id",
				mcp.Description(
					"Target tab or iframe target by ID (from list_tabs)",
				),
			),
			mcp.WithString(
				"title",
				mcp.Description("Target tab by title substring"),
			),
			mcp.WithString(
				"url",
				mcp.Description("Target tab or iframe target by URL substring"),
			),
		),
		mcp.NewTypedToolHandler(s.Screenshot),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ReadBody,
			mcp.WithDescription(
				"Read the HTML body of a browser tab. Saves to download directory and returns the file path. Targets the active tab by default.",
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
		mcp.NewTypedToolHandler(s.ReadBody),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Download,
			mcp.WithDescription(
				"Save a file a browser tab has already loaded - a PDF in the viewer, an image, any resource the tab holds. Reads the bytes out of the browser rather than requesting them again, so sign-ins and bot checks the tab already cleared still apply and no second request reaches the site. Navigate to the file first, then call this. Targets a page tab, never an iframe target: a PDF in the viewer carries its URL on both. Name is optional and defaults to the last segment of the tab's URL. Returns the path written, the byte count and the media type of what was actually written - check the media type, since a tab showing a block page or a login wall saves that page rather than the file.",
			),
			mcp.WithString(
				"tab_id",
				mcp.Description("Target tab by ID (from list_tabs)"),
			),
			mcp.WithString(
				generativeConstant.ParameterTitle,
				mcp.Description("Target tab by title substring"),
			),
			mcp.WithString(
				"url",
				mcp.Description("Target tab by URL substring"),
			),
			mcp.WithString(
				generativeConstant.ParameterName,
				mcp.Description(
					"File name to write, including its extension; defaults to the last segment of the tab's URL",
				),
			),
		),
		mcp.NewTypedToolHandler(s.Download),
	)
}
