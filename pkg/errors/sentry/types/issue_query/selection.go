package issue_query

import "github.com/funtimecoding/soil/pkg/errors/constant"

type Selection struct {
	Criterion    constant.IssueCriterion
	Organization string
	Identifier   string
	Short        string
}
