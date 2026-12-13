package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"net/http"
	"time"
)

func (c *Client) AnnouncePresence(
	x context.Context,
	place string,
	state string,
	since time.Time,
) error {
	r, e := c.client.AnnouncePresenceWithResponse(
		x,
		place,
		client.AnnouncePresenceJSONRequestBody{
			State: client.PresenceAnnouncementState(state),
			Since: since,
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
