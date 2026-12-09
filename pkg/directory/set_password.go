package directory

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/go-ldap/ldap/v3"
)

func (c *Client) SetPassword(
	x context.Context,
	distinguishedName string,
	password string,
) error {
	connection, e := c.connect(x)

	if e != nil {
		return e
	}

	defer errors.PanicClose(connection)
	_, f := connection.PasswordModify(
		ldap.NewPasswordModifyRequest(distinguishedName, "", password),
	)

	return classify(connection.Failure(f), distinguishedName)
}
