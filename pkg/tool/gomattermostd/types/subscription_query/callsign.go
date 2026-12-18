package subscription_query

import "github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"

func (q *Query) Callsign(v string) *Query {
	q.selection = Selection{
		Criterion: constant.SubscriptionCallsignCriterion,
		Callsign:  v,
	}

	return q
}
