package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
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

	i.Fields.Unknowns.Set(m.ByName(name).Key, value)

	return nil
}
