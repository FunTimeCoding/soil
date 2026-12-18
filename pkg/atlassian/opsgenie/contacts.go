package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/contact"
)

func (c *Client) Contacts(x context.Context, user string) []contact.Contact {
	r, e := c.userClient.Contact.List(
		x,
		&contact.ListRequest{UserIdentifier: user},
	)
	errors.PanicOnError(e)

	return r.Contact
}
