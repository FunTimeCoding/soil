package model_context

import (
	"context"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/mark3labs/mcp-go/mcp"
	"time"
)

func (s *Server) list(
	x context.Context,
	r mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	f := entry_filter.New()

	if y := r.GetString(constant.System, ""); y != "" {
		f.System(y)
	}

	if v := r.GetString(constant.Service, ""); v != "" {
		f.Service(v)
	}

	if u := r.GetString(constant.Actor, ""); u != "" {
		f.Actor(u)
	}

	if start := r.GetString(constant.Start, ""); start != "" {
		i, parseFail := time.Parse(time.RFC3339, start)

		if parseFail != nil {
			return response.Fail("invalid start format: %v", parseFail)
		}

		f.Start(i)
	}

	if end := r.GetString(constant.End, ""); end != "" {
		u, parseFail := time.Parse(time.RFC3339, end)

		if parseFail != nil {
			return response.Fail("invalid end format: %v", parseFail)
		}

		f.End(u)
	}

	if l := r.GetFloat(generativeConstant.ParameterLimit, 0); l != 0 {
		f.Limit(int(l))
	}

	entries, e := s.service.Entries(x, f)

	if e != nil {
		return s.answer(x, e)
	}

	return response.Success(
		"Found %d entries:\n%s",
		len(entries),
		notation.MarshalIndent(entries),
	)
}
