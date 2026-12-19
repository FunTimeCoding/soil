package assistant

func (c *Client) Start() {
	c.supervisor.Start()
}
