package directory

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/go-ldap/ldap/v3"
)

func (c *Client) Modify(
	x context.Context,
	distinguishedName string,
	attributes map[string][]string,
) error {
	connection, e := c.connect(x)

	if e != nil {
		return e
	}

	defer errors.PanicClose(connection)
	request := ldap.NewModifyRequest(distinguishedName, nil)

	for name, values := range attributes {
		if len(values) == 0 {
			request.Delete(name, nil)

			continue
		}

		request.Replace(name, values)
	}

	return classify(
		connection.Failure(connection.Modify(request)),
		distinguishedName,
	)
}
