package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/rule_query"
)

func (s *Service) SelectRules(
	x context.Context,
	instance string,
	q *rule_query.Query,
) ([]*rule.Rule, error) {
	if e := q.Validate(); e != nil {
		return nil, e
	}

	v, f := s.Rules(x, instance)

	if f != nil {
		return nil, f
	}

	var result []*rule.Rule

	for _, r := range v {
		if q.Admits(r) {
			result = append(result, r)
		}
	}

	return result, nil
}
