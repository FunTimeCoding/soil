package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) MetaProject(
	x context.Context,
	key string,
) (*jira.MetaProject, error) {
	meta, e := c.CreateMeta(x, key)

	if e != nil {
		return nil, e
	}

	result := meta.GetProjectWithKey(key)

	if result == nil {
		return nil, not_found.New("project", key)
	}

	return result, nil
}
