package mock_client

import "context"

func (c *Client) RequestPowerState(
	_ context.Context,
	state int,
) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.requested = append(c.requested, state)
	c.state = settled(state)

	return nil
}
