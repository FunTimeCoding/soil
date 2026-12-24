package model_context

import linkaceConstant "github.com/funtimecoding/soil/pkg/linkace/constant"

func offsetPage(
	offset int,
	limit int,
) int {
	if offset <= 0 {
		return 1
	}

	pageSize := limit

	if pageSize <= 0 {
		pageSize = linkaceConstant.DefaultPageSize
	}

	return (offset / pageSize) + 1
}
