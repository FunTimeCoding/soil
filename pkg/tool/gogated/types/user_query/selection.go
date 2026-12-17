package user_query

import "github.com/funtimecoding/soil/pkg/tool/gogated/constant"

type Selection struct {
	Criterion  constant.UserCriterion
	Identifier string
	Mail       string
	Directory  string
}
