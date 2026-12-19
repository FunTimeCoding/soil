package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/contact"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Contacts(x context.Context) ([]*contact.Contact, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Contact, bool, error) {
			result, _, f := c.client.TenancyAPI.TenancyContactsList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return contact.NewSlice(rows), nil
}
