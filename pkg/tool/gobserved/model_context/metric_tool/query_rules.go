package metric_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/metric_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/metric_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
	"strings"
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

	v, e := s.service.Rules(x, instance)

	if e != nil {
		return s.answer(x, e)
	}

	ruleType := a.Type

	if ruleType == "" {
		ruleType = prometheusConstant.AlertType
	}

	switch ruleType {
	case prometheusConstant.AlertType, prometheusConstant.RecordType, prometheusConstant.AllType:
	default:
		return response.Fail(
			"invalid type: %s (expected alert, record, or all)",
			ruleType,
		)
	}

	var filtered []*rule.Rule

	for _, r := range v {
		if ruleType == prometheusConstant.AlertType && !r.IsAlert() {
			continue
		}

		if ruleType == prometheusConstant.RecordType && !r.IsRecord() {
			continue
		}

		if a.Name != "" && !strings.Contains(r.Name, a.Name) {
			continue
		}

		if a.Group != "" && !strings.Contains(r.Group, a.Group) {
			continue
		}

		if a.State != "" && r.State != a.State {
			continue
		}

		filtered = append(filtered, r)
	}

	return response.SuccessAny(
		metric_convert.NewRuleResult(filtered, int(a.Limit), int(a.Offset)),
	)
}
