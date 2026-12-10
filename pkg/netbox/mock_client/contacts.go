package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/contact"
)

func (c *Client) Contacts(context.Context) ([]*contact.Contact, error) {
	return nil, c.Failure
}
