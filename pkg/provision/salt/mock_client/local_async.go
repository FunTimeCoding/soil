package mock_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (c *Client) LocalAsync(
	_ context.Context,
	target string,
	function string,
	a []string,
) (string, error) {
	if e := c.failures.Caller(); e != nil {
		return "", e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	arguments := make([]any, 0, len(a))

	for _, v := range a {
		arguments = append(arguments, v)
	}

	job := response.Job{
		JID:       fmt.Sprintf("%020d", len(c.jobs)+1),
		Function:  function,
		Arguments: arguments,
		Target:    target,
	}
	c.jobs = append(c.jobs, job)

	return job.JID, nil
}
