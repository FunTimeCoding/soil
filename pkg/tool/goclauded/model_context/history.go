package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/timeline_entry"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/argument"
	"github.com/mark3labs/mcp-go/mcp"
	"strings"
	"time"
)

func (s *Server) history(
	x context.Context,
	q mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	_, e := s.resolveCaller(x, constant.History)

	if e != nil {
		return s.answer(x, e)
	}

	a := argument.Timeline{
		Limit:  int(q.GetFloat(constant.Limit, 20)),
		Offset: int(q.GetFloat(constant.Offset, 0)),
		Full:   q.GetBool(constant.Full, false),
	}

	if kind := q.GetString(constant.Kind, ""); kind != "" {
		a.Kinds = strings.Split(kind, ",")
	}

	maximumAgeText := q.GetString(constant.MaximumAge, "")
	minimumAgeText := q.GetString(constant.MinimumAge, "")

	if maximumAgeText != "" {
		maximumAge, e := time.ParseDuration(maximumAgeText)

		if e != nil {
			return response.Fail("invalid since duration: %v", e)
		}

		a.Start = time.Now().Add(-maximumAge).UTC().Format(time.RFC3339)
	}

	if minimumAgeText != "" {
		minimumAge, e := time.ParseDuration(minimumAgeText)

		if e != nil {
			return response.Fail("invalid before duration: %v", e)
		}

		a.End = time.Now().Add(-minimumAge).UTC().Format(time.RFC3339)
	}

	merged, f := s.event.Timeline(x, a)

	if f != nil {
		return s.answer(x, f)
	}

	if len(merged) == 0 {
		return response.Success("No events recorded.")
	}

	var lines []string

	for _, e := range merged {
		lines = append(lines, timeline_entry.Format(e))
	}

	return response.Success(join.NewLine(lines))
}
