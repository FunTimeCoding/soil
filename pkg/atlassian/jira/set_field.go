package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/field_query"
)

func (c *Client) SetField(
	x context.Context,
	i *jira.Issue,
	name string,
	value any,
) error {
	m, e := c.FieldMap(x)

	if e != nil {
		return e
	}

	i.Fields.Unknowns.Set(m.Field(field_query.New().Name(name)).Key, value)

	return nil
}
