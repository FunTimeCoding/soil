package opsgenie

func (c *Client) TeamKey(
	name string,
	key string,
) {
	c.teamKeys[name] = key
}
