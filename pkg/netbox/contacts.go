package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/contact"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Contacts(x context.Context) ([]*contact.Contact, error) {
	result, _, e := c.client.TenancyAPI.TenancyContactsList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return contact.NewSlice(result.Results), nil
}
