package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/provision/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) runs(
	x context.Context,
	r mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	result, e := s.service.Recent(
		x,
		r.GetInt(constant.Limit, 20),
		r.GetString(constant.Status, ""),
	)

	if e != nil {
		return s.answer(x, e)
	}

	current, f := s.service.Status(x)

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
