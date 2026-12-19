package prometheus

func (c *Client) GraphLink(expression string) string {
	return GraphLocator(c.link, expression).String()
}
