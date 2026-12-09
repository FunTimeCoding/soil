package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/field_map"
)

func (c *Client) FieldMap(context.Context) (*field_map.Map, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return nil, nil
}
