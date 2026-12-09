package jira

import "context"

func (c *Client) Transition(
	x context.Context,
	key string,
	transitionIdentifier string,
) error {
	r, e := c.client.Issue.DoTransitionWithContext(x, key, transitionIdentifier)

	return WrapError(r, e)
}
