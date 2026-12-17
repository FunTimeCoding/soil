package prefix_query

import "github.com/funtimecoding/soil/pkg/netbox/constant"

func (q *Query) Description(v string) *Query {
	q.selection = Selection{
		Criterion:   constant.PrefixDescriptionCriterion,
		Description: v,
	}

	return q
}
