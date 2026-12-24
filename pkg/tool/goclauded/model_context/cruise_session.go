package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/refusal"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) cruiseSession(
	x context.Context,
	q mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	c, e := s.resolveCaller(x, constant.CruiseTool)

	if e != nil {
		return s.answer(x, e)
	}

	sessionIdentifier, failed, f := s.targetSession(
		x,
		c,
		q.GetString(constant.Target, ""),
	)

	if failed != nil || f != nil {
		return failed, f
	}

	if grace := q.GetString(constant.Grace, ""); grace != "" {
		if g := s.cruise.Set(x, sessionIdentifier, grace); g != nil {
			if refusal.Is(g) {
				return response.Fail(g.Error())
			}

			return s.answer(x, g)
		}
	}

	setting, h := s.cruise.Setting(x, sessionIdentifier)

	if h != nil {
		return s.answer(x, h)
	}

	return response.Success(cruiseLine(setting, s.cruise.Grace(setting)))
}
