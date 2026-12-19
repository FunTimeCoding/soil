package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/technitium/record"
)

func (c *Client) MustRecords(
	x context.Context,
	domain string,
	listZone bool,
) []*record.Record {
	result, e := c.Records(x, domain, listZone)
	errors.PanicOnError(e)

	return result
}
