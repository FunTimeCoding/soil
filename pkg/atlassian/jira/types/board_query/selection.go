package board_query

import "github.com/funtimecoding/soil/pkg/atlassian/constant"

type Selection struct {
	Criterion  constant.JiraBoardCriterion
	Identifier int
	Name       string
}
