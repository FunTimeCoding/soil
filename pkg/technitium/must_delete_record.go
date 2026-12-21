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
	errors.Panic(c.DeleteRecord(x, domain, recordType, value))
}
