package habitica

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/cron"
)

func (c *Client) Cron(x context.Context) (*cron.Cron, error) {
	before, e := c.user(x)

	if e != nil {
		return cron.Stub(), e
	}

	if !before.NeedsCron {
		result := cron.New()
		result.LastCron = before.LastCron

		return result, nil
	}

	if f := c.basic.PostDiscard(x, "/cron"); f != nil {
		return cron.Stub(), f
	}

	after, g := c.user(x)

	if g != nil {
		return cron.Stub(), g
	}

	result := cron.New()
	result.RolledOver = true
	result.LastCron = after.LastCron
	result.Old = before.Stats
	result.New = after.Stats

	return result, nil
}
