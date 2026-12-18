package subscription_query

import "github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"

type Selection struct {
	Criterion constant.SubscriptionCriterion
	Callsign  string
	Root      string
}
