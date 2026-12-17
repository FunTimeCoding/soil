package project_query

import "github.com/funtimecoding/soil/pkg/gitlab/constant"

type Selection struct {
	Criterion  constant.ProjectCriterion
	Identifier int64
	Path       string
}
