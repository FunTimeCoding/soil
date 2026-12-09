package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/trivago/tgo/tcontainer"
)

func (c *Client) SetField(
	_ context.Context,
	i *jira.Issue,
	name string,
	value any,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return e
	}

	if i.Fields.Unknowns == nil {
		i.Fields.Unknowns = tcontainer.NewMarshalMap()
	}

	i.Fields.Unknowns.Set(name, value)

	return nil
}
