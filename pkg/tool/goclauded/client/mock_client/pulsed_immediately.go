package mock_client

func (c *Client) PulsedImmediately(sessionIdentifier string) []string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	var result []string

	for _, p := range c.Pulses {
		if p.Session == sessionIdentifier && p.Immediate {
			result = append(result, p.Body)
		}
	}

	return result
}
