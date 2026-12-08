package lint

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func scopeDetail(
	o *option.Lint,
	paths []string,
) string {
	if len(o.Scopes) == 0 {
		return ""
	}

	count := 0

	for _, p := range paths {
		if InScope(o, p) && !o.Skipped(p) {
			count++
		}
	}

	return fmt.Sprintf("scope %s (%d selected)", join.Comma(o.Scopes), count)
}
