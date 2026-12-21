package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/peer/retry"
)

func (c *Client) waitDriver(x context.Context) {
	_, e := retry.Poll(
		x,
		constant.LadybirdDriverWait,
		constant.LadybirdDriverPoll,
		c.Reachable,
	)
	errors.Panic(e)
}
