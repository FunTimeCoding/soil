package metric_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func Rules(v []*rule.Rule) []server.Rule {
	result := []server.Rule{}

	for _, r := range v {
		result = append(result, Rule(r))
	}

	return result
}
