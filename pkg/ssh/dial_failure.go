package ssh

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/connection"
)

func (c *Client) dialFailure(
	x context.Context,
	e error,
) error {
	if x.Err() != nil {
		return fmt.Errorf("dial %s: %w", c.host, context.Cause(x))
	}

	if f := connection.Classify(e); f != nil {
		if f.Host == "" {
			return connection.New(f.Kind, c.host, f.Path, f.Reason)
		}

		return f
	}

	return fmt.Errorf("dial %s: %w", c.host, e)
}
