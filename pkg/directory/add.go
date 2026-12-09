package directory

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/go-ldap/ldap/v3"
)

func (c *Client) Add(
	x context.Context,
	distinguishedName string,
	attributes map[string][]string,
) error {
	connection, e := c.connect(x)

	if e != nil {
		return e
	}

	defer errors.PanicClose(connection)
	request := ldap.NewAddRequest(distinguishedName, nil)

	for name, values := range attributes {
		request.Attribute(name, values)
	}

	return classify(
		connection.Failure(connection.Add(request)),
		distinguishedName,
	)
}
