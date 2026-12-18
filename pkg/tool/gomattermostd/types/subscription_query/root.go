package subscription_query

import "github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"

func (q *Query) Root(v string) *Query {
	q.selection = Selection{
		Criterion: constant.SubscriptionRootCriterion,
		Root:      v,
	}

	return q
}
