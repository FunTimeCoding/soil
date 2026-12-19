package frame_probe

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
)

func FrameProbe(x context.Context) {
	c := chromium.NewEnvironment()
	defer c.Close()
	printNotation(x)
	printTargets(x, c)
	printFrameTrees(x, c)
	printIframeRoots(x, c)
}
