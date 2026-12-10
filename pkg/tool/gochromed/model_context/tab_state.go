package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/model_context/tab_response"
	"github.com/funtimecoding/soil/pkg/tool/gochromed/types/selector"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) TabState(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.TabState,
) (*mcp.CallToolResult, error) {
	v, e := s.service.TabStates(
		x,
		selector.New(a.TabIdentifier, a.Title, a.Locator),
		a.IncludeLoaded,
	)

	if e != nil {
		return s.captureDetail(x, e)
	}

	var tabs []*tab_response.Response

	for _, t := range v.Tabs {
		r := tab_response.New(t.Identifier, t.Title, t.Locator)
		r.Ready = t.Ready
		tabs = append(tabs, r)
	}

	return response.SuccessAny(
		map[string]any{"total": v.Total, "loaded": v.Loaded, "tabs": tabs},
	)
}
