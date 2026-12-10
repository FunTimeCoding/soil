package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/contact"
)

func (c *Client) MustContacts(x context.Context) []*contact.Contact {
	result, e := c.Contacts(x)
	errors.PanicOnError(e)

	return result
}
