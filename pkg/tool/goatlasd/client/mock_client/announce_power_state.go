package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"slices"
	"time"
)

func (c *Client) AnnouncePowerState(
	x context.Context,
	host string,
	state string,
	startTime time.Time,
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

	v := client.PowerState{
		HostName:    host,
		State:       state,
		StartTime:   startTime,
		ObserveTime: time.Now(),
	}
	c.announced = append(c.announced, v)
	c.PowerStateList = slices.DeleteFunc(
		c.PowerStateList,
		func(p client.PowerState) bool { return p.HostName == host },
	)
	c.PowerStateList = append(c.PowerStateList, v)

	return nil
}
