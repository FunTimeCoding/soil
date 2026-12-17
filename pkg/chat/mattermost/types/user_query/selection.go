package user_query

import "github.com/funtimecoding/soil/pkg/chat/constant"

type Selection struct {
	Criterion  constant.MattermostUserCriterion
	Identifier string
	Name       string
}
