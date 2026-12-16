package report

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func printFailed(packages []string) {
	if len(packages) == 0 {
		return
	}

	console.Format(
		"%d packages do not compile, so their names and references are partial: %s\n\n",
		len(packages),
		join.CommaSpace(packages),
	)
}
