package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) prepare(x context.Context) {
	if len(c.option.Events) > 0 {
		errors.Panic(c.Subscribe(x, c.option.Events...))
	}

	for _, p := range c.option.Preloads {
		_, e := c.send(x, constant.LadybirdPreloadMethod, p)
		errors.Panic(e)
	}
}
