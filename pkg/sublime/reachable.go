package sublime

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (c *Client) Reachable(x context.Context) error {
	r, e := c.requester.Send(request.Get("/views").WithContext(x))

	if e != nil {
		return fmt.Errorf("reach plugin: %w", e)
	}

	errors.LogClose(r.Body)

	return nil
}
