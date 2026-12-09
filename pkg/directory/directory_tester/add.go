package directory_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
)

func add(
	x context.Context,
	c *directory.Client,
	name string,
	attributes map[string][]string,
) {
	e := c.Add(x, name, attributes)

	if conflict.Is(e) {
		return
	}

	errors.PanicOnError(e)
}
