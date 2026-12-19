package metric_convert

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/paginate"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func RuleResult(
	v []*rule.Rule,
	limit int,
	offset int,
) *server.RuleResult {
	return &server.RuleResult{
		Rules: paginate.Slice(Rules(v), limit, offset),
		Total: len(v),
	}
}
