package close_tab

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func Wake(x context.Context) {
	c := chromium.NewEnvironment()
	c.Start(x)
	defer c.Close()
	identifier := environment.Required("CHROMIUM_TAB_ID")
	console.Format("waking tab %s...\n", identifier)
	e := c.Wake(x, identifier)

	if e != nil {
		console.Format("error: %s\n", e)

		return
	}

	console.Line("woke")
}
