package token_summary

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"

func percentile(
	sorted []int,
	rank int,
) int {
	return sorted[(len(sorted)-1)*rank/constant.WholePercent]
}
