package chromium

import (
	"github.com/chromedp/chromedp"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
)

func (c *Client) ready() error {
	c.connecting.Lock()
	defer c.connecting.Unlock()

	if y, okay := c.scope.Context(); !okay || y.Err() != nil {
		return unavailable.Format(constant.ChromiumNotRunning)
	}

	if c.listening && c.context.Err() == nil {
		return nil
	}

	if c.context.Err() != nil {
		c.renew()
	}

	if _, e := chromedp.Targets(c.context); e != nil {
		c.renew()

		return c.dialFailure(e)
	}

	if e := c.listenTargets(); e != nil {
		c.renew()

		return c.dialFailure(e)
	}

	c.listening = true

	return nil
}
