package frame_probe

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/console"
)

func printFrameTrees(x context.Context, c *chromium.Client) {
	console.Line("=== Page.getFrameTree per page tab ===")

	for _, t := range c.MustTabs(x) {
		if t.Type != constant.ChromiumPageTabType {
			continue
		}

		console.Format("tab %s %s\n", t.Identifier, t.Locator)
		printFrame(frameTree(c, t.Identifier), 1)
	}
}
