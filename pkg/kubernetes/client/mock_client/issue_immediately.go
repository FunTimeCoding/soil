package mock_client

func (c *Client) IssueImmediately() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.issueImmediately = true
}
