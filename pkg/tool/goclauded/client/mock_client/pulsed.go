package mock_client

func (c *Client) Pulsed(sessionIdentifier string) []string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	var result []string

	for _, p := range c.Pulses {
		if p.Session == sessionIdentifier {
			result = append(result, p.Body)
		}
	}

	return result
}
