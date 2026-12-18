package field_query

import "github.com/funtimecoding/soil/pkg/atlassian/constant"

type Selection struct {
	Criterion  constant.JiraFieldCriterion
	Identifier string
	Name       string
}
