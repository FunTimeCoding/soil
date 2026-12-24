package mock_client

import "gitlab.com/gitlab-org/api/client-go/v3"

func (c *Client) recordVariables(v []*gitlab.PipelineVariableOptions) {
	result := make(map[string]string, len(v))

	for _, o := range v {
		if o.Key != nil && o.Value != nil {
			result[*o.Key] = *o.Value
		}
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.pipelineVariables = append(c.pipelineVariables, result)
}
