package frame_probe

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/notation"
)

func printTargets(c *chromium.Client) {
	console.Line("=== Target.getTargets ===")
	targets, e := c.Targets(context.Background())
	errors.PanicOnError(e)

	for _, t := range targets {
		console.Line(notation.MarshalIndent(t))
	}
}
