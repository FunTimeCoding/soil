package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustCreate(
	x context.Context,
	name string,
	instance string,
	summary string,
	description string,
	generator string,
) {
	errors.Panic(c.Create(x, name, instance, summary, description, generator))
}
