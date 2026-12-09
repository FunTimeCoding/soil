package directory

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/go-ldap/ldap/v3"
)

func (c *Client) Delete(
	x context.Context,
	distinguishedName string,
) error {
	connection, e := c.connect(x)

	if e != nil {
		return e
	}

	defer errors.PanicClose(connection)

	return classify(
		connection.Failure(
			connection.Del(ldap.NewDelRequest(distinguishedName, nil)),
		),
		distinguishedName,
	)
}
