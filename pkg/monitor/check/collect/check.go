package collect

import (
	"context"
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor/fetch"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func Check(
	x context.Context,
	dryRun bool,
	parallel bool,
	collectors []string,
) {
	if parallel {
		console.Format("Collectors: %s\n", join.Comma(collectors))

		return
	}

	for _, s := range collectors {
		console.Format("Command: %s\n", s)

		if dryRun {
			continue
		}

		if items := fetch.Run(x, s); len(items) > 0 {
			for _, i := range items {
				console.Format("  %s: %s\n", i.Identifier, i.Detail)
			}
		} else {
			console.Line("  No items")
		}
	}
}
