package jira

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/field_map"
)

func (c *Client) FieldMap(x context.Context) (*field_map.Map, error) {
	c.fieldMutex.Lock()
	defer c.fieldMutex.Unlock()

	if c.fieldMap != nil {
		return c.fieldMap, nil
	}

	fields, e := c.Fields(x)

	if e != nil {
		return nil, e
	}

	c.fieldMap = field_map.New(fields)

	return c.fieldMap, nil
}
