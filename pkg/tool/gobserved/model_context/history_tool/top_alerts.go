package history_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/history_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/history_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) topAlerts(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.TopAlerts,
) (*mcp.CallToolResult, error) {
	w, e := historyWindow(a.Start, a.End)

	if e != nil {
		return s.answer(x, e)
	}

	n := int(a.Count)

	if n <= 0 {
		n = prometheusConstant.HistoryTopDefault
	}

	v, e := s.reader.Top(x, n, w)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(history_convert.Tops(v))
}
