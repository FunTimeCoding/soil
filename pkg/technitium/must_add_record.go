package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/technitium/record"
)

func (c *Client) MustAddRecord(
	x context.Context,
	domain string,
	recordType string,
	value string,
) *record.Record {
	result, e := c.AddRecord(x, domain, recordType, value)
	errors.PanicOnError(e)

	return result
}
