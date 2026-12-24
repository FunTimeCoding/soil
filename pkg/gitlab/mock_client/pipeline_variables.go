package mock_client

import "slices"

func (c *Client) PipelineVariables() []map[string]string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return slices.Clone(c.pipelineVariables)
}
