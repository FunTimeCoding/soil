package example

import (
	"context"
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"time"
)

func Open(x context.Context) {
	c := chromium.NewEnvironment()
	c.Start(x)
	defer c.Close()
	errors.Panic(
		c.Run(
			x,
			chromedp.Navigate(locator.New("pkg.go.dev").Path("/time").String()),
			chromedp.Sleep(1*time.Second),
		),
	)
}
