package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func Tab() {
	c := chromium.NewEnvironment()
	defer c.Close()
	x := context.Background()
	console.Format(
		"Body: %+v",
		protocol.New(
			x,
			c,
			environment.Required("CHROMIUM_EXAMPLE_TAB"),
		).MustBody(x),
	)
}
