package history_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/history_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/history_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
	"slices"
)

func (s *Server) alertHistory(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.AlertHistory,
) (*mcp.CallToolResult, error) {
	w, e := historyWindow(a.Start, a.End)

	if e != nil {
		return s.answer(x, e)
	}

	var v []record.Record

	if a.Name == "" {
		v, e = s.reader.Recent(x, w)
	} else {
		v, e = s.reader.Records(x, record_query.New().Name(a.Name))
		v = slices.DeleteFunc(
			v,
			func(r record.Record) bool { return !w.Contains(r.Start) },
		)
	}

	if e != nil {
		return s.answer(x, e)
	}

	limit := int(a.Limit)

	if limit <= 0 {
		limit = constant.HistoryPageLimit
	}

	return response.SuccessAny(history_convert.Page(v, limit, int(a.Offset)))
}
