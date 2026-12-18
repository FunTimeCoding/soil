package subscription_query

import (
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/watched_request"
)

type Selection struct {
	Criterion constant.SubscriptionCriterion
	Callsign  string
	Request   *watched_request.Key
}
