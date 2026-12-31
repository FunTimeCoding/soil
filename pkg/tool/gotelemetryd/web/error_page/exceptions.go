package error_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/exception"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Exceptions(v []*exception.Exception) gomponents.Node {
	var result []gomponents.Node

	for _, e := range v {
		if len(v) > 1 {
			result = append(
				result,
				html.H3(
					gomponents.Text(fmt.Sprintf("%s: %s", e.Type, e.Value)),
				),
			)
		}

		var lines []string

		for _, f := range e.Stack() {
			lines = append(lines, f.Text())
		}

		if len(lines) > 0 {
			result = append(
				result,
				html.Pre(gomponents.Text(join.NewLine(lines))),
			)
		}
	}

	return gomponents.Group(result)
}
