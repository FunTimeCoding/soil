package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDeleteRecord(
	x context.Context,
	domain string,
	recordType string,
	value string,
) {
	errors.PanicOnError(c.DeleteRecord(x, domain, recordType, value))
}
