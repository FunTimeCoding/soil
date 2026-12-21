package chromium

import (
	"context"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
)

func (c *Client) AcquireTarget(identifier string) (context.Context, error) {
	if e := c.ready(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if x, okay := c.targets[identifier]; okay {
		if x.Err() == nil {
			return x, nil
		}

		delete(c.targets, identifier)
	}

	x, _ := chromedp.NewContext(
		c.context,
		chromedp.WithTargetID(target.ID(identifier)),
		chromedp.WithDetachOnCancel(),
	)
	c.targets[identifier] = x

	return x, nil
}
