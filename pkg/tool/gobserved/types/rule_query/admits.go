package rule_query

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"strings"
)

func (q *Query) Admits(r *rule.Rule) bool {
	switch q.Type {
	case "", prometheusConstant.AlertType:
		if !r.IsAlert() {
			return false
		}
	case prometheusConstant.RecordType:
		if !r.IsRecord() {
			return false
		}
	}

	return strings.Contains(r.Name, q.Name) &&
		strings.Contains(r.Group, q.Group) &&
		(q.State == "" || r.State == q.State)
}
