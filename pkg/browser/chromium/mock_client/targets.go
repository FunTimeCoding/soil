package mock_client

import (
	"context"
	"github.com/chromedp/cdproto/target"
)

func (c *Client) Targets(context.Context) ([]*target.Info, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return []*target.Info{}, nil
}
