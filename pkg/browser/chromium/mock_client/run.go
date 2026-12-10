package mock_client

import (
	"context"
	"github.com/chromedp/chromedp"
)

func (c *Client) Run(
	_ context.Context,
	_ ...chromedp.Action[chromedp.Void],
) error {
	return c.Failure
}
