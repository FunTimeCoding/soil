package dashboard

import "github.com/funtimecoding/soil/pkg/tool/gobserved/constant"

func expression(query string) string {
	result := constant.RangeVariablePattern.ReplaceAllString(
		query,
		constant.RangeDuration,
	)

	return constant.MacroPattern.ReplaceAllString(
		result,
		constant.MacroDuration,
	)
}
