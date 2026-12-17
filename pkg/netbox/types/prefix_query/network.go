package prefix_query

import "github.com/funtimecoding/soil/pkg/netbox/constant"

func (q *Query) Network(v string) *Query {
	q.selection = Selection{
		Criterion: constant.PrefixNetworkCriterion,
		Network:   v,
	}

	return q
}
