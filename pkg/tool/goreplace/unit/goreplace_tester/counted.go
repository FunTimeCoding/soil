package goreplace_tester

import (
	"fmt"
	textConstant "github.com/funtimecoding/soil/pkg/text/constant"
	"strings"
)

func Counted(
	count int,
	search string,
	replace string,
) string {
	return strings.Join(
		[]string{
			fmt.Sprintf("%s %d", textConstant.SearchMarker, count),
			search,
			textConstant.DividerMarker,
			replace,
			textConstant.ReplaceMarker,
			"",
		},
		"\n",
	)
}
