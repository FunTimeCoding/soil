package metric_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/metric_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/metric_tool/argument"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/rule_query"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) queryRules(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.QueryRules,
) (*mcp.CallToolResult, error) {
	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	v, e := s.service.SelectRules(
		x,
		instance,
		rule_query.New(a.Type, a.Name, a.Group, a.State),
	)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		metric_convert.RuleResult(v, int(a.Limit), int(a.Offset)),
	)
}
