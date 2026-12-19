package metric_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/metric_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/metric_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
	"strings"
	"time"
)

func (s *Server) labelValues(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.LabelValues,
) (*mcp.CallToolResult, error) {
	if a.Label == "" {
		return response.Fail("label is required")
	}

	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	var matches []string

	if a.Matches != "" {
		matches = strings.Split(a.Matches, ",")
	}

	span := time.Hour

	if a.MaximumAge != "" {
		d, f := time.ParseDuration(a.MaximumAge)

		if f != nil {
			return response.Fail("invalid since: %s", f)
		}

		span = d
	}

	v, e := s.service.LabelValues(x, instance, a.Label, matches, span)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		metric_convert.LabelResult(v, int(a.Limit), int(a.Offset)),
	)
}
