package refusing_source

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) CreateSite(context.Context, string) (*site.Site, error) {
	return nil, c.refusal
}
