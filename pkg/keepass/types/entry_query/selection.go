package entry_query

import "github.com/funtimecoding/soil/pkg/keepass/constant"

type Selection struct {
	Criterion  constant.EntryCriterion
	Identifier string
	Title      string
	User       string
}
