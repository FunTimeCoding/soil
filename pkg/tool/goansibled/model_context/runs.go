package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/provision/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) runs(
	x context.Context,
	r mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	limit := r.GetInt(constant.Limit, 20)
	var result []run.Run
	var e error

	if status := r.GetString(constant.Status, ""); status != "" {
		result, e = s.service.RecentWithStatus(limit, status)
	} else {
		result, e = s.service.Recent(limit)
	}

	if e != nil {
		return s.answer(x, e)
	}

	current, f := s.service.Status()

	if f != nil {
		return s.answer(x, f)
	}

	list := model_context.RunList{
		Pause: model_context.NewPauseSummary(current.Pause),
		Runs:  make([]*model_context.RunSummary, len(result)),
	}

	for i := range result {
		list.Runs[i] = model_context.NewRunSummary(&result[i])
	}

	return response.SuccessAny(list)
}
