package group_query

import "github.com/funtimecoding/soil/pkg/keepass/constant"

type Selection struct {
	Criterion constant.GroupCriterion
	Path      string
	Name      string
}
