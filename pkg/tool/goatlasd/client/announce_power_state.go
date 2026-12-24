package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"net/http"
	"time"
)

func (c *Client) AnnouncePowerState(
	x context.Context,
	host string,
	state string,
	startTime time.Time,
) error {
	r, e := c.client.AnnouncePowerStateWithResponse(
		x,
		host,
		client.AnnouncePowerStateJSONRequestBody{
			State:     client.PowerStateAnnouncementState(state),
			StartTime: startTime,
		},
	)

	if e != nil {
		return e
	}

	if r.StatusCode() != http.StatusNoContent {
		return refusal.New("announce presence", r.HTTPResponse, r.Body)
	}

	return nil
}
