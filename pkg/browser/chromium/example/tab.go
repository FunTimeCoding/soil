package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func Tab(x context.Context) {
	c := chromium.NewEnvironment()
	c.Start(x)
	defer c.Close()
	console.Format(
		"Body: %+v",
		protocol.New(
			x,
			c,
			environment.Required("CHROMIUM_EXAMPLE_TAB"),
		).MustBody(x),
	)
}
