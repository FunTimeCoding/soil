package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"slices"
	"time"
)

func (c *Client) AnnouncePresence(
	x context.Context,
	place string,
	state string,
	since time.Time,
) error {
	c.mutex.Lock()
	delay := c.delay
	c.mutex.Unlock()

	select {
	case <-x.Done():
		return x.Err()
	case <-time.After(delay):
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return c.Failure
	}

	v := client.Presence{
		PlaceName: place,
		State:     state,
		Since:     since,
		Seen:      time.Now(),
	}
	c.announced = append(c.announced, v)
	c.PresenceList = slices.DeleteFunc(
		c.PresenceList,
		func(p client.Presence) bool { return p.PlaceName == place },
	)
	c.PresenceList = append(c.PresenceList, v)

	return nil
}
