package sentry

import (
	"context"
	"fmt"
)

func (c *Client) DeleteIssue(
	x context.Context,
	organization string,
	identifier string,
) error {
	return c.basic.Delete(
		x,
		fmt.Sprintf("organizations/%s/issues/%s", organization, identifier),
	)
}
