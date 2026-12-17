package prefix_query

import "github.com/funtimecoding/soil/pkg/netbox/constant"

type Selection struct {
	Criterion   constant.PrefixCriterion
	Network     string
	Description string
}
