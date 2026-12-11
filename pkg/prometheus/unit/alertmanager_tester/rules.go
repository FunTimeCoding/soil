package alertmanager_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func Rules(names ...string) *rule_list.List {
	result := rule_list.New()
	group := &v1.RuleGroup{Name: "kilo"}

	for _, n := range names {
		result.Add(rule.NewAlert(&v1.AlertingRule{Name: n}, group))
	}

	return result
}
