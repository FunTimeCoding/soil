package subscription_query

import (
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/watched_request"
)

func (q *Query) Request(v *watched_request.Key) *Query {
	q.selection = Selection{
		Criterion: constant.SubscriptionRequestCriterion,
		Request:   v,
	}

	return q
}
