package alert_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/alert_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/alert_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
	"strings"
)

func (s *Server) listSilences(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ListSilences,
) (*mcp.CallToolResult, error) {
	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.Silences(x, instance, a.Expired)

	if e != nil {
		return s.answer(x, e)
	}

	result := alert_convert.Silences(v)

	if a.Filter != "" {
		var filtered []*alert_convert.SlimSilence

		for _, s := range result {
			if strings.Contains(s.Rule, a.Filter) ||
				strings.Contains(s.Match, a.Filter) {
				filtered = append(filtered, s)
			}
		}

		result = filtered
	}

	return response.SuccessAny(
		alert_convert.NewSilenceResult(result, int(a.Limit), int(a.Offset)),
	)
}
