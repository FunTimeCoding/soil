package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/convert"
	"github.com/mark3labs/mcp-go/mcp"
	"time"
)

func (s *Server) getTopAlerts(
	x context.Context,
	r mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	n := r.GetInt(constant.N, 25)
	w := window.Whole()

	if v := r.GetString(constant.Start, ""); v != "" {
		t, e := time.Parse(time.RFC3339, v)

		if e != nil {
			return response.Fail("invalid start format: %v", e)
		}

		w.WithStart(t)
	}

	if v := r.GetString(constant.End, ""); v != "" {
		t, e := time.Parse(time.RFC3339, v)

		if e != nil {
			return response.Fail("invalid end format: %v", e)
		}

		w.WithEnd(t)
	}

	records, f := s.service.TopAlerts(x, n, w)

	if f != nil {
		return s.answer(x, f)
	}

	return response.Success(
		"Top %d alerts:\n%s",
		len(records),
		notation.MarshalIndent(convert.TopAlerts(records)),
	)
}
