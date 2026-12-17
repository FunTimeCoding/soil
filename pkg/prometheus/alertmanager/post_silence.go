package alertmanager

import (
	"context"
	"time"
)

func (c *Client) PostSilence(
	x context.Context,
	identifier string,
	alert string,
	comment string,
	start time.Time,
	end time.Time,
) (string, error) {
	return c.postMatchers(
		x,
		identifier,
		silenceMatchers(alert, nil),
		c.author,
		comment,
		start,
		end,
	)
}
