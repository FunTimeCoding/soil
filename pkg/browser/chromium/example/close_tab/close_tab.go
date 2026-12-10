package close_tab

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func CloseTab() {
	c := chromium.NewEnvironment()
	defer c.Close()
	x := context.Background()
	console.Line("listing tabs via HTTP...")

	for _, t := range c.MustTabs(x) {
		if t.Type != constant.ChromiumPageTabType {
			continue
		}

		console.Format("  %s %s\n", t.Identifier, t.Title)
	}

	console.Format("listing targets via CDP...\n")
	targets, f := c.Targets(x)
	errors.PanicOnError(f)

	for _, t := range targets {
		console.Format("  %s %s\n", t.TargetID, t.Title)
	}

	identifier := environment.Optional("CHROMIUM_TAB_ID")

	if identifier == "" {
		return
	}

	console.Format("closing tab %s...\n", identifier)
	e := c.CloseTab(x, identifier)

	if e != nil {
		console.Format("error: %s\n", e)

		return
	}

	console.Line("tab closed")
}
