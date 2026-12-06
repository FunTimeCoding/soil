package model_context

import (
	"context"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/filter"
	"github.com/mark3labs/mcp-go/mcp"
	"time"
)

func (s *Server) list(
	x context.Context,
	r mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	filter := filter.New()

	if y := r.GetString(constant.System, ""); y != "" {
		filter.System = y
	}

	if v := r.GetString(constant.Service, ""); v != "" {
		filter.Service = v
	}

	if u := r.GetString(constant.Actor, ""); u != "" {
		filter.Actor = u
	}

	if since := r.GetString(constant.Since, ""); since != "" {
		i, parseFail := time.Parse(time.RFC3339, since)

		if parseFail != nil {
			return response.Fail("invalid since format: %v", parseFail)
		}

		filter.Window.WithStart(i)
	}

	if until := r.GetString(constant.Until, ""); until != "" {
		u, parseFail := time.Parse(time.RFC3339, until)

		if parseFail != nil {
			return response.Fail("invalid until format: %v", parseFail)
		}

		filter.Window.WithEnd(u)
	}

	if l := r.GetFloat(generativeConstant.ParameterLimit, 0); l > 0 {
		filter.Limit = int(l)
	}

	entries, e := s.service.Entries(filter)

	if e != nil {
		return s.answer(x, e)
	}

	return response.Success(
		"Found %d entries:\n%s",
		len(entries),
		notation.MarshalIndent(entries),
	)
}
